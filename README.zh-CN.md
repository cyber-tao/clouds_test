# Clouds Test

[English](README.md) · **简体中文**

在自己的电脑上对比各云平台地域的 IPv4 Ping 延迟。Go 命令行工具显示全部结果，并对收到回复的节点分组排名：中国大陆和海外。便携版覆盖 Windows、macOS、Linux 的 x86-64 和 ARM64 架构，无需 Git、Go 或 Python 即可使用。

## 快速开始

复制一条命令到终端。脚本识别系统和架构，下载最新正式 GitHub Release 中对应的二进制文件，核对该版本的 SHA-256 后开始测试。运行结束会清理临时文件，不安装程序，也不需要管理员权限。

**Linux 或 macOS** — 需要 Bash、`curl`、`tar`、常用 Shell 工具、任意一种 SHA-256 工具（`sha256sum`、`shasum` 或 `openssl`），以及系统的 `ping` 命令。精简 Linux 系统可能需要安装 `iputils-ping` 等软件包来提供 `ping`。

```bash
curl -fsSL --proto '=https' https://raw.githubusercontent.com/cyber-tao/clouds_test/HEAD/scripts/run-clouds-test.sh | bash
```

**Windows** — 在 PowerShell 5.1 或更高版本运行。程序使用 Windows 内置的 ICMP API，不依赖 `ping.exe`。

```powershell
irm 'https://raw.githubusercontent.com/cyber-tao/clouds_test/HEAD/scripts/run-clouds-test.ps1' | iex
```

上述命令会通过 HTTPS 下载并直接执行项目脚本；对二进制核对 SHA-256 不等同于给脚本签名。你可以先查看 [Bash](scripts/run-clouds-test.sh) 或 [PowerShell](scripts/run-clouds-test.ps1) 源码，也可以手动下载便携版。一行命令需要默认分支上已有脚本，且[已发布的正式版本](https://github.com/cyber-tao/clouds_test/releases/latest)包含对应文件。如果尚未发布，可以[从源码构建](#从源码构建)。

### 下载一次，重复使用

从 [GitHub Releases](https://github.com/cyber-tao/clouds_test/releases) 下载对应文件，与同一版本的 `SHA256SUMS` 核对。`amd64` 对应 x86-64（含 Intel Mac），`arm64` 对应 ARM64（含 Apple 芯片 Mac）。

| 系统 | 文件 | 运行方式 |
| --- | --- | --- |
| Windows | `clouds-test-windows-{amd64,arm64}.exe` | 双击运行，或在 PowerShell 执行 `.\clouds-test-windows-amd64.exe`（以实际文件名为准）。 |
| macOS | `clouds-test-darwin-{amd64,arm64}.tar.gz` | 解包后在「终端」运行 `./clouds-test`。 |
| Linux | `clouds-test-linux-{amd64,arm64}.tar.gz` | 解包后在终端运行 `./clouds-test`。 |

macOS 的 Gatekeeper 可能阻止未经签名或公证的下载文件。启动脚本不会修改系统安全设置。如果遇到拦截，请使用可用的可信签名版本，或从源码构建。如果系统缺少 `ping` 或权限不足，程序不会自动提权。

## 筛选节点和排名

以下示例使用 macOS/Linux 解包后的程序。在 Windows 上，将命令开头替换为实际的 `.exe` 路径。

```bash
./clouds-test --cloud AWS Aliyun --location "Hong Kong" Japan --top 3
./clouds-test --file ./cloud_servers.csv --location 'Singapore|Tokyo'
./clouds-test --no-update --cloud Vultr
./clouds-test --help
```

| 参数 | 作用 |
| --- | --- |
| `-c`、`--cloud` | 精确匹配一个或多个云厂商名，区分大小写。 |
| `-l`、`--location` | 地域匹配任一指定的 Go 正则表达式，不区分大小写。 |
| `-f`、`--file` | 只使用指定的 UTF-8 CSV，不下载其他清单，也不回退到其他清单。 |
| `-t`、`--top` | 每组最多展示的成功节点数。默认为 `5`，`0` 隐藏排名。 |
| `-w`、`--workers` | 并行探测数，范围为 `1` 至 `64`。默认 `min(32, CPU 核心数 + 4)`。 |
| `-d`、`--domestic-pattern` | 使用不区分大小写的 Go 正则表达式重划国内分组。默认匹配含 `China`、且不含 `Hong Kong` 或 `Taipei` 的位置。 |
| `--no-update` | 跳过在线 CSV 请求，仍使用缓存或内置清单发起 Ping。 |
| `--version` | 显示程序版本，不发送网络请求。 |

在支持的终端中，程序会显示实时进度条和带边框的结果表格。配色沿用 Python 版：低于 100 ms 为绿色，100 ms 至不足 200 ms 为黄色，200 ms 及以上或探测失败为红色。设置环境变量 `NO_COLOR=1` 可关闭配色。重定向输出时使用纯文本。

## 服务器清单与测量限制

未指定 `--file` 或 `--no-update` 时，程序会在每次运行时从 GitHub 拉取最新[服务器清单](https://raw.githubusercontent.com/cyber-tao/clouds_test/HEAD/cloud_servers.csv)。下载或校验失败时，依次回退到上次有效的用户缓存和二进制内置的清单，并输出本次使用的来源。更新公开 CSV 不需要重新构建程序。一行启动与清单更新是独立的：启动脚本需要联网下载程序，而已下载的二进制即使无法访问 GitHub，也可以使用内置清单。

CSV 表头为 `cloud,location,endpoint`。`endpoint` 使用 IPv4 地址或主机名，不带协议、端口或路径。在线、缓存和内置清单只允许探测公网 IPv4 地址；显式指定的 CSV 也可用于测试自己的本地网络。

结果是**从当前网络到所列端点的一次 ICMP 往返时延**，不是带宽，也不能定位到单栋机房、具体可用区或实例。区域服务可能通过共享入口响应；即使能解析 DNS 且服务正常，也可能不回复 ICMP。程序分别显示 DNS 失败、无应答和本机探测错误，失败的节点不参与排名。

### 测试端点与地域依据

优先使用厂商公开的测速节点；没有可核实的专用节点时，使用有文档支持的区域服务端点。不把动态解析的主机名固化为 IP。

| 平台 | 端点类型与地域依据 |
| --- | --- |
| AWS | 官方 [EC2 Reachability Test](http://ec2-reachability.amazonaws.com/) 测试 IPv4，每个列出的商业地域选一个，含中国地域，不含 Local Zones、GovCloud 和主权云。 |
| Vultr | [Vultr FAQ](https://www.vultr.com/company/faq/) 的 Looking Glass 主机名，按[官方地域列表](https://api.vultr.com/v2/regions?per_page=100)核对。 |
| Linode | [Akamai 数据中心测速指南](https://techdocs.akamai.com/cloud-computing/docs/how-to-choose-a-data-center)和[地区测速页](https://www.akamai.com/cloud/speed-test)，含部分同城不同站点的独立测速主机名。 |
| Contabo | [Contabo 地域页](https://contabo.com/en/locations/)推荐的 Ookla 地区测速节点；[欧盟对象存储端点](https://docs.contabo.com/docs/storage/object-storage/)仅为区域参考，不是已确认的德国城市级测速地址。 |
| 阿里云 | [OSS 区域与外网端点](https://help.aliyun.com/zh/oss/user-guide/regions-and-endpoints)。 |
| Oracle | [OCI 商业区域（OC1）](https://docs.oracle.com/en-us/iaas/Content/General/Concepts/regions.htm)的 Object Storage 端点。 |
| 百度智能云 | [BOS 国内区域](https://cloud.baidu.com/doc/BOS/s/akrqd2wcx)和[BOS 国际站区域](https://intl.cloud.baidu.com/zh/doc/BOS/s/akrqd2wcx-intl)。 |
| 华为云 | [OBS 区域与终端节点](https://support.huaweicloud.com/usermanual-obs/obs_41_0003.html)。 |
| 腾讯云 | [COS 地域与访问域名](https://www.tencentcloud.com/document/product/436/6224)，金融专区单独标注。 |
| UCloud | [US3 地域与域名](https://github.com/UCloudDoc-Team/ufile/blob/master/introduction/region.md)。 |

## 从源码构建

安装 Go 1.26 或更高版本，在项目根目录运行以下命令，不需要 C 工具链。

```bash
go vet ./...
go build -o dist/clouds-test .
./dist/clouds-test --help
```

在 Windows 上，执行 `go build -o dist/clouds-test.exe .` 构建，再运行 `.\dist\clouds-test.exe --help`。

要在 Linux 上本地准备六种平台的发行文件，可运行 `bash scripts/package-release.sh --version v1.0.0`（替换为实际版本）。手动运行 **Package and release** 只上传构建产物。正式发布时，先把验证过的提交推到默认分支，再推送指向该提交的 `vMAJOR.MINOR.PATCH` 标签。工作流在 Windows、macOS 和 Linux 上执行原生检查，将六个制品和 `SHA256SUMS` 一并发布，之后使用公开启动脚本对正式版本进行冒烟验证。

## 许可证

[MIT](LICENSE)
