<!-- SPDX-FileCopyrightText: 2026 TOSSI Foundation -->
<!-- SPDX-License-Identifier: Apache-2.0 -->

<p align="center">
  <img src="docs/images/tossi_logo.webp" width="96" alt="TOSSI logo">
</p>

<h1 align="center">TOSSI Core NSSF</h1>

<p align="center">
  The Network Slice Selection Function of TOSSI Core, the 5G standalone core of the TOSSI Foundation.
</p>

<p align="center">
  <a href="https://tossi.org/docs/"><b>Documentation</b></a>
  &nbsp;·&nbsp;
  <a href="https://github.com/TOSSI-Foundation/TOSSI-CORE">TOSSI Core</a>
  &nbsp;·&nbsp;
  <a href="#build-from-source">Build from source</a>
</p>

## Overview

The NSSF selects the network slices that serve a UE. The AMF asks it which slices a UE may use when the UE registers,
and which network slice instance serves a PDU session. The AMF also tells the NSSF which slices it supports in each
tracking area.

TOSSI Core NSSF is based on the SD-Core NSSF (Open Networking Foundation), which is derived from free5GC. It runs as
one of the network functions of [TOSSI Core](https://github.com/TOSSI-Foundation/TOSSI-CORE). It registers with the
NRF, and takes its PLMN and slice settings from TOSSI NMS.

| Item | Value |
|---|---|
| Version | 3.1.2 (see `VERSION`) |
| Go module | `github.com/TOSSI-Foundation/tossi-nssf` |
| Container image | `tossi/nssf:<version>` |
| Configuration | a YAML file (`nssf -cfg <file>`) and settings polled from TOSSI NMS |
| Licence | Apache-2.0 |

## Features

| Feature | Description |
|---|---|
| Slice selection | Serves Nnssf_NSSelection for registration and for PDU session establishment. |
| NSSAI availability | Serves Nnssf_NSSAIAvailability: an NF stores, updates and deletes the S-NSSAIs it supports per tracking area, and can subscribe to changes. |
| Network configuration | Polls TOSSI NMS every 5 seconds for the PLMNs and S-NSSAIs it serves. |
| Observability | Prometheus metrics. |

## What TOSSI adds

These changes are in the git history of this repository, on top of the upstream code.

| Change | Description |
|---|---|
| NF load | With `enableNfLoadReport`, each NRF heartbeat carries the NSSF's CPU load as a percentage of `nfLoadCpus` (or of the container's CPU limit). |
| Log lines | Structured key and value log lines with short PLMN and slice values, a start line with version and build, a ready line, and a status line with uptime and memory use. `TOSSI_STATUS_INTERVAL` sets how often it is written (default 1 minute, 0 turns it off). |
| Shared libraries | Uses [tossi-libs](https://github.com/TOSSI-Foundation/tossi-libs) for OpenAPI models and logging, in place of the separate upstream libraries. |

## Interfaces

| Interface | Service or protocol | Notes |
|---|---|---|
| SBI | `nnssf-nsselection`, `nnssf-nssaiavailability` | Address, port and scheme in `sbi`. |
| SBI (consumer) | NRF | The NRF at `nrfUri`. |
| Metrics | Prometheus `/metrics` | Port 8080. |

## Configuration

The NSSF is started with a configuration file:

```sh
nssf -cfg <nssf_config_file.yaml>
```

An example file is `test/conf/test_nssf_config.yaml`. The main settings are under `configuration`:

| Key | Use |
|---|---|
| `sbi` | Scheme, addresses, port and TLS files of the SBI server. |
| `serviceNameList` | The SBI services this NSSF offers. |
| `nrfUri` | The NRF. |
| `nsiList` | The network slice instances of each S-NSSAI. |
| `amfSetList`, `amfList`, `taList` | AMF sets and tracking areas with their supported S-NSSAIs. |
| `mappingListFromPlmn` | S-NSSAI mappings for other home PLMNs. |
| `webuiUri` | The TOSSI NMS address, with `http://` or `https://`. Default `http://webui:5001`. |
| `enableNfLoadReport`, `nfLoadCpus` | Load in the NRF heartbeat. Optional. |

If TOSSI NMS is served over HTTPS with a private certificate authority, install that CA certificate in the NSSF's
trust store.

## Build from source

The module needs [tossi-libs](https://github.com/TOSSI-Foundation/tossi-libs) next to it, because `go.mod` replaces
`github.com/TOSSI-Foundation/Tossi-libs` with `../tossi-libs`. Go 1.26 or later is required.

```sh
git clone https://github.com/TOSSI-Foundation/tossi-libs.git
git clone https://github.com/TOSSI-Foundation/tossi-nssf.git
cd tossi-nssf

make build          # bin/nssf
make test-local     # unit tests
make help           # all targets
```

To stamp the version in the start line, pass it to the linker:

```sh
make build TOSSI_LDFLAGS="-X github.com/TOSSI-Foundation/Tossi-libs/util/logger.version=$(cat VERSION)"
```

The container image is built from the `Dockerfile`. tossi-libs is a second build context:

```sh
docker build --build-context tossilibs=../tossi-libs -t tossi/nssf:$(cat VERSION) .
```

Set `--build-arg DEBUG_TOOLS=true` to add debugging tools to the image.

## Project layout

```text
nssf.go                entry point
nsselection/           Nnssf_NSSelection API
nssaiavailability/     Nnssf_NSSAIAvailability API
producer/              service logic behind the APIs
consumer/              NRF client
context/               NSSF context
nfregistration/        NRF registration, heartbeat and load report
polling/               configuration from TOSSI NMS
factory/               configuration file
metrics/               Prometheus metrics
service/               start-up of the server
util/                  helpers and log text
test/                  example configuration and test helpers
docs/                  images and security policy
```

## License

Licensed under the Apache License, Version 2.0 (see [LICENSE](LICENSE)). This repository contains code from the
projects listed in References; their copyright notices are kept in the source files and in [NOTICE.txt](NOTICE.txt).

## References

| Project | Use in this repository | Licence |
|---|---|---|
| [SD-Core NSSF](https://github.com/omec-project/nssf) (Open Networking Foundation) | Upstream project this repository is forked from | Apache-2.0 |
| [free5GC](https://www.free5gc.org/) | Original code of SD-Core NSSF | Apache-2.0 |
| [tossi-libs](https://github.com/TOSSI-Foundation/tossi-libs) | OpenAPI models and clients, logging | Apache-2.0 |
| TOSSI NMS | Source of the PLMN and S-NSSAI configuration | Apache-2.0 |
| [tossi-nrf](https://github.com/TOSSI-Foundation/tossi-nrf) | Registration of the NSSF | Apache-2.0 |
| [Gin](https://github.com/gin-gonic/gin) | HTTP server of the SBI | MIT |
| [json-patch](https://github.com/evanphx/json-patch) | NSSAI availability updates | BSD-3-Clause |
| [google/uuid](https://github.com/google/uuid) | Identifiers | BSD-3-Clause |
| [Prometheus Go client](https://github.com/prometheus/client_golang) | Metrics | Apache-2.0 |
| [zap](https://go.uber.org/zap) | Logging | MIT |
| [urfave/cli](https://github.com/urfave/cli) | Command line | MIT |
| [go.yaml.in/yaml](https://go.yaml.in/yaml/v4) | Configuration file | Apache-2.0 |
| 3GPP TS 23.501 | System architecture for the 5G System (5GS) | Specification |
| 3GPP TS 29.531 | 5G System; Network Slice Selection Services; Stage 3 | Specification |
| 3GPP TS 29.510 | 5G System; Network function repository services; Stage 3 | Specification |
