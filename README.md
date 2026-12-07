# Clouds Test

**English** · [简体中文](README.zh-CN.md)

Compare IPv4 ping times to cloud regions from your own computer. The Go CLI shows every result and ranks responding endpoints in two groups: mainland China and overseas. Ready-to-run builds target Windows, macOS, and Linux on x86-64 and ARM64. You don't need Git, Go, or Python to use them.

## Quick start

Copy one command into a terminal. It detects your system and architecture, downloads the matching binary from the latest stable GitHub Release, checks its SHA-256 against that release, and starts testing. The launcher removes its temporary files afterward. It doesn't install anything or ask for elevated permissions.

**Linux or macOS** — requires Bash, `curl`, `tar`, standard shell utilities, a SHA-256 tool (`sha256sum`, `shasum`, or `openssl`), and the system `ping` command. On minimal Linux installations, `ping` may come from a package such as `iputils-ping`.

```bash
curl -fsSL --proto '=https' https://raw.githubusercontent.com/cyber-tao/clouds_test/HEAD/scripts/run-clouds-test.sh | bash
```

**Windows** — in PowerShell 5.1 or later. The program uses Windows' built-in ICMP API rather than `ping.exe`.

```powershell
irm 'https://raw.githubusercontent.com/cyber-tao/clouds_test/HEAD/scripts/run-clouds-test.ps1' | iex
```

These commands execute a script from this project over HTTPS; the binary checksum is not a signature for the script. Review the [Bash](scripts/run-clouds-test.sh) or [PowerShell](scripts/run-clouds-test.ps1) source, or download the binary manually if you prefer. The one-line commands require these scripts on the default branch and a [published release](https://github.com/cyber-tao/clouds_test/releases/latest) with the matching files. If none is available yet, [build from source](#build-from-source).

### Download once and reuse

From [GitHub Releases](https://github.com/cyber-tao/clouds_test/releases), download the matching file and compare its SHA-256 with `SHA256SUMS` from the same release. `amd64` is for x86-64 (including Intel Macs); `arm64` is for ARM64 (including Apple Silicon).

| System | File | Run |
| --- | --- | --- |
| Windows | `clouds-test-windows-{amd64,arm64}.exe` | Double-click it, or run `.\clouds-test-windows-amd64.exe` in PowerShell (use the actual filename). |
| macOS | `clouds-test-darwin-{amd64,arm64}.tar.gz` | Extract it and run `./clouds-test` in Terminal. |
| Linux | `clouds-test-linux-{amd64,arm64}.tar.gz` | Extract it and run `./clouds-test` in a terminal. |

macOS Gatekeeper may block an unsigned or unnotarized download. The launcher does not change system security settings. If your Mac blocks the download, use a trusted signed release when available or build from source. No automatic elevation is attempted if `ping` is unavailable or lacks permission.

## Filter and rank endpoints

The examples use the extracted macOS/Linux binary. On Windows, substitute the `.exe` path.

```bash
./clouds-test --cloud AWS Aliyun --location "Hong Kong" Japan --top 3
./clouds-test --file ./cloud_servers.csv --location 'Singapore|Tokyo'
./clouds-test --no-update --cloud Vultr
./clouds-test --help
```

| Option | Behavior |
| --- | --- |
| `-c`, `--cloud` | Match one or more exact, case-sensitive provider names. |
| `-l`, `--location` | Match any of the supplied case-insensitive Go regular expressions against the location. |
| `-f`, `--file` | Use only this UTF-8 CSV, without fetching or falling back to another server list. |
| `-t`, `--top` | Show up to this many replies per group. Default: `5`; `0` hides the rankings. |
| `-w`, `--workers` | Parallel probes, from `1` to `64`. Default: `min(32, CPUs + 4)`. |
| `-d`, `--domestic-pattern` | Override the mainland grouping with a case-insensitive Go regular expression. By default, locations contain `China` but not `Hong Kong` or `Taipei`. |
| `--no-update` | Skip the online CSV request; still run probes using the cache or bundled list. |
| `--version` | Print the program version without making a network request. |

On a supported terminal, the CLI shows a live progress bar and bordered result tables. As in the Python version, latency is green below 100 ms, yellow from 100 ms up to (but not including) 200 ms, and red at 200 ms or above or when a probe fails. Set `NO_COLOR=1` to disable color. Redirected output uses plain text.

## Server list and measurement limits

On each run without `--file` or `--no-update`, the program tries to fetch the latest [server list](https://raw.githubusercontent.com/cyber-tao/clouds_test/HEAD/cloud_servers.csv) from GitHub. If the download or validation fails, it uses the last valid user cache, then the list bundled with the binary. It prints the source it used. Updating the published CSV does not require rebuilding the CLI. The launcher and the CSV update are independent: the launcher needs Internet access to get a program, while a downloaded binary can use its bundled list without GitHub access.

The CSV header is `cloud,location,endpoint`. Use an IPv4 address or hostname without a scheme, port, or path. The bundled, cached, and online lists are restricted to public IPv4 destinations. An explicitly supplied CSV can also target addresses on your own network.

A result is **one ICMP round-trip time from your current network to the listed endpoint**. It does not measure bandwidth or locate an individual building, availability zone, or instance. A regional service can respond through a shared frontend or drop ICMP even when DNS and the service work. DNS failures, lack of a reply, and local probe errors are shown separately; failed probes are not ranked.

### Endpoint sources

We favor public test endpoints and use documented regional service endpoints where no dedicated test endpoint is verified. We keep hostnames rather than freezing addresses returned by DNS.

| Provider | Endpoint type and regional reference |
| --- | --- |
| AWS | Official [EC2 Reachability Test](http://ec2-reachability.amazonaws.com/) IPv4 addresses, one per listed commercial region including China, excluding Local Zones, GovCloud, and sovereign cloud. |
| Vultr | Looking Glass hosts from the [Vultr FAQ](https://www.vultr.com/company/faq/), matched against the [region list](https://api.vultr.com/v2/regions?per_page=100). |
| Linode | [Akamai data center testing guide](https://techdocs.akamai.com/cloud-computing/docs/how-to-choose-a-data-center) and [regional speed tests](https://www.akamai.com/cloud/speed-test), including distinct hosts for some sites in the same city. |
| Contabo | Regional Ookla test servers referenced by [Contabo's locations](https://contabo.com/en/locations/). The [EU Object Storage endpoint](https://docs.contabo.com/docs/storage/object-storage/) is a regional reference, not a verified German city-level test host. |
| Aliyun | [OSS regions and public endpoints](https://help.aliyun.com/zh/oss/user-guide/regions-and-endpoints). |
| Oracle | Object Storage endpoints in [OCI commercial regions (OC1)](https://docs.oracle.com/en-us/iaas/Content/General/Concepts/regions.htm). |
| Baidu | BOS endpoints for [mainland regions](https://cloud.baidu.com/doc/BOS/s/akrqd2wcx) and the [international site](https://intl.cloud.baidu.com/zh/doc/BOS/s/akrqd2wcx-intl). |
| Huawei | [OBS regions and endpoints](https://support.huaweicloud.com/usermanual-obs/obs_41_0003.html). |
| Tencent | [COS regions and access domains](https://www.tencentcloud.com/document/product/436/6224); finance zones are labeled separately. |
| UCloud | [US3 regions and endpoints](https://github.com/UCloudDoc-Team/ufile/blob/master/introduction/region.md). |

## Build from source

Install Go 1.26 or newer and run these from the project root. You do not need a C toolchain.

```bash
go vet ./...
go build -o dist/clouds-test .
./dist/clouds-test --help
```

On Windows, build with `go build -o dist/clouds-test.exe .` and run `.\dist\clouds-test.exe --help`.

To prepare the six release assets locally on Linux, run `bash scripts/package-release.sh --version v1.0.0`, substituting the intended version. Running **Package and release** manually only uploads build artifacts. To publish, push the verified commit to the default branch, then push its `vMAJOR.MINOR.PATCH` tag. The workflow runs native checks on Windows, macOS, and Linux, publishes all six assets with `SHA256SUMS`, and smoke-tests the public launchers against the release.

## License

[MIT](LICENSE)
