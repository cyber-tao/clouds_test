package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

//go:embed cloud_servers.csv
var bundledServers []byte

var (
	datasetHeader = []string{"cloud", "location", "endpoint"}
	dnsLabel      = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?$`)
	numericLabel  = regexp.MustCompile(`^[0-9]+$`)
)

type node struct {
	cloud, location, endpoint string
}

type dataset struct {
	nodes      []node
	source     string
	publicOnly bool
}

func loadDataset(ctx context.Context, file string, noUpdate bool, diag io.Writer) (dataset, error) {
	if file != "" {
		nodes, err := readDatasetFile(file, false)
		if err != nil {
			return dataset{}, fmt.Errorf("read server list %q: %w", file, err)
		}
		return dataset{nodes: nodes, source: fmt.Sprintf("file %q", file)}, nil
	}

	cacheDir, cacheErr := os.UserCacheDir()
	var cachePath string
	if cacheErr == nil {
		cachePath = filepath.Join(cacheDir, projectName, serverFile)
	}

	if !noUpdate {
		client := &http.Client{
			Timeout:       updateTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		}
		nodes, raw, err := downloadDataset(ctx, client, serverURL)
		if err == nil {
			if cacheErr != nil {
				fmt.Fprintf(diag, "Server list cache unavailable: %v\n", cacheErr)
			} else if err := writeCache(cachePath, raw); err != nil {
				fmt.Fprintf(diag, "Could not save server list cache: %v\n", err)
			}
			return dataset{nodes: nodes, source: "online (GitHub)", publicOnly: true}, nil
		}
		if ctx.Err() != nil {
			return dataset{}, ctx.Err()
		}
		fmt.Fprintf(diag, "Online server list unavailable: %v\n", err)
	}

	if cacheErr == nil {
		nodes, err := readDatasetFile(cachePath, true)
		if err == nil {
			return dataset{nodes: nodes, source: "local cache", publicOnly: true}, nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			fmt.Fprintf(diag, "Cached server list unavailable: %v\n", err)
		}
	}

	nodes, err := parseDataset(bundledServers, true)
	if err != nil {
		return dataset{}, fmt.Errorf("invalid bundled server list: %w", err)
	}
	return dataset{nodes: nodes, source: "bundled snapshot", publicOnly: true}, nil
}

func downloadDataset(ctx context.Context, client *http.Client, url string) ([]node, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if resp.ContentLength > maxDatasetBytes {
		return nil, nil, fmt.Errorf("server list exceeds %d bytes", maxDatasetBytes)
	}
	raw, err := readDatasetBytes(resp.Body)
	if err != nil {
		return nil, nil, err
	}
	nodes, err := parseDataset(raw, true)
	return nodes, raw, err
}

func readDatasetFile(path string, publicOnly bool) ([]node, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	raw, err := readDatasetBytes(file)
	if err != nil {
		return nil, err
	}
	return parseDataset(raw, publicOnly)
}

func readDatasetBytes(r io.Reader) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(r, maxDatasetBytes+1))
	if err == nil && len(raw) > maxDatasetBytes {
		err = fmt.Errorf("server list exceeds %d bytes", maxDatasetBytes)
	}
	return raw, err
}

func parseDataset(raw []byte, publicOnly bool) ([]node, error) {
	if !utf8.Valid(raw) {
		return nil, errors.New("expected a UTF-8 CSV file")
	}
	r := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))))
	r.FieldsPerRecord = len(datasetHeader)
	header, err := r.Read()
	if err != nil || !slices.Equal(header, datasetHeader) {
		return nil, fmt.Errorf("expected CSV header %s", strings.Join(datasetHeader, ","))
	}
	var nodes []node
	for {
		fields, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		if len(nodes) >= maxDatasetRows {
			return nil, fmt.Errorf("server list exceeds %d entries", maxDatasetRows)
		}
		line, _ := r.FieldPos(0)
		for i, field := range fields {
			fields[i] = strings.TrimSpace(field)
			if fields[i] == "" || strings.ContainsFunc(field, unicode.IsControl) {
				return nil, fmt.Errorf("CSV line %d: invalid %s field", line, datasetHeader[i])
			}
		}
		if !validEndpoint(fields[2], publicOnly) {
			return nil, fmt.Errorf("CSV line %d: invalid or disallowed IPv4 endpoint %q", line, fields[2])
		}
		nodes = append(nodes, node{cloud: fields[0], location: fields[1], endpoint: fields[2]})
	}
	if len(nodes) == 0 {
		return nil, errors.New("server list has no entries")
	}
	return nodes, nil
}

func validEndpoint(endpoint string, publicOnly bool) bool {
	if addr, err := netip.ParseAddr(endpoint); err == nil {
		return allowedAddress(addr, publicOnly)
	}
	name := strings.TrimSuffix(endpoint, ".")
	if len(name) > 253 || publicOnly && !strings.Contains(name, ".") {
		return false
	}
	labels := strings.Split(name, ".")
	if numericLabel.MatchString(labels[len(labels)-1]) {
		return false
	}
	for _, label := range labels {
		if !dnsLabel.MatchString(label) {
			return false
		}
	}
	return true
}

func writeCache(path string, raw []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".cloud-servers-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(raw)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
