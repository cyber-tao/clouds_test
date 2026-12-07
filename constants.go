package main

import "time"

const (
	projectName     = "clouds-test"
	serverFile      = "cloud_servers.csv"
	serverURL       = "https://raw.githubusercontent.com/cyber-tao/clouds_test/HEAD/" + serverFile
	maxDatasetBytes = 1 << 20
	maxDatasetRows  = 4096
	updateTimeout   = 5 * time.Second

	defaultTop         = 5
	defaultWorkerLimit = 32
	defaultWorkerExtra = 4
	maxWorkers         = 64
	progressInterval   = 10
	china              = "china"
	hongKong           = "hong kong"
	taipei             = "taipei"

	resolveTimeout   = 3 * time.Second
	echoTimeout      = 2 * time.Second
	pingProcessGrace = time.Second
)
