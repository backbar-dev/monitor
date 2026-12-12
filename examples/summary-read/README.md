# Read a Monitor summary with curl

This local experiment for provisional BEP 0003, Declared application connections, checks one ordinary HTTP read. The reader uses the Compose service name and sends `GET /api/monitor/v1/summary`. Only Monitor mounts the test evidence. The reader gets its answer over HTTP.

## Run the example

Use a Git checkout, Python 3.11 or later, tar, and Docker Compose v2 or later with Linux containers. Monitor runs as linux/amd64. An Arm host needs amd64 emulation for the provider. The curl image uses the host platform. Use a local Docker engine that can mount your temporary directory.

From this directory, run the offline reader tests first.

```sh
python3 -B -m unittest -v test_read
```

The example uses pinned images and never pulls them automatically. If they are absent, obtain the two images first.

```sh
docker pull --platform linux/amd64 ghcr.io/backbar-dev/monitor@sha256:97d6092139e633d848d4fe2680f52000baaa0797c25224451fadf29a9af5505b
docker pull curlimages/curl@sha256:3fb7e13e5d179a845c97d78204f3f1064d1907037f26a3ebf91710571151fd93
python3 -B read.py
python3 -B read.py --empty
```

Each command that runs Monitor creates an internal network without host ports. The runner removes its Compose project on exit. It prints the project name so you can identify the resources if Docker stops unexpectedly.

## Interpret the response

The first run exports the committed test fixture into a temporary directory. Expect HTTP 200 and stale evidence. The snapshot was generated on 6 December 2026 at 21:45:43 UTC and becomes stale after 90 seconds. At exactly 90 seconds it is still fresh. Just afterwards Monitor reports a stale state while the whole-second age still reads 90. The check compares the JSON data with a fixed digest and evaluates the reported age against the provider's clock. It checks the fixture revision, API schema, snapshot identity, age and payload. A stale reading is historical.

The second run gives Monitor an empty directory. Expect HTTP 200, an unavailable snapshot and no data. Missing evidence cannot establish a measured zero. A connection failure or an unexpected HTTP status fails either run. Curl can retry during startup.

The pinned Monitor image is independent of the branch you checked out. This exercise measures neither latency nor live service health. It makes no claim about HTTPS, application identity or enforcement of a declared relationship.
