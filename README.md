# Docker volume plugin for sshFS

This plugin allows you to mount remote folder using sshfs in your container easily.

[![CI](https://github.com/hgarfer/docker-volume-sshfs/actions/workflows/ci.yml/badge.svg)](https://github.com/hgarfer/docker-volume-sshfs/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/hgarfer/docker-volume-sshfs)](https://goreportcard.com/report/github.com/hgarfer/docker-volume-sshfs)

## Usage

### Using a password

1 - Install the plugin

```
$ docker plugin install hgarfer/sshfs

# or to enable debug 
docker plugin install hgarfer/sshfs DEBUG=1

# or to change where plugin state is stored
docker plugin install hgarfer/sshfs state.source=<any_folder>
```

2 - Create a volume

> Make sure the ***source path on the ssh server was exists***.
> 
> Or you'll be failed while use/mount the volume.

```
$ docker volume create -d hgarfer/sshfs -o sshcmd=<user@host:path> -o password=<password> [-o port=<port>] [-o <any_sshfs_-o_option> ] sshvolume
sshvolume
$ docker volume ls
DRIVER              VOLUME NAME
local               2d75de358a70ba469ac968ee852efd4234b9118b7722ee26a1c5a90dcaea6751
local               842a765a9bb11e234642c933b3dfc702dee32b73e0cf7305239436a145b89017
local               9d72c664cbd20512d4e3d5bb9b39ed11e4a632c386447461d48ed84731e44034
local               be9632386a2d396d438c9707e261f86fd9f5e72a7319417901d84041c8f14a4d
local               e1496dfe4fa27b39121e4383d1b16a0a7510f0de89f05b336aab3c0deb4dda0e
hgarfer/sshfs         sshvolume
```

3 - Use the volume

```
$ docker run -it -v sshvolume:<path> busybox ls <path>
```

### Using an ssh key

1 - Install the plugin

```
$ docker plugin install hgarfer/sshfs sshkey.source=/home/<user>/.ssh/

# or to enable debug 
docker plugin install hgarfer/sshfs DEBUG=1 sshkey.source=/home/<user>/.ssh/

# or to change where plugin state is stored
docker plugin install hgarfer/sshfs state.source=<any_folder> sshkey.source=/home/<user>/.ssh/
```

2 - Create a volume

> Make sure the ***source path on the ssh server was exists***.
> 
> Or you'll be failed while use/mount the volume.

```
$ docker volume create -d hgarfer/sshfs -o sshcmd=<user@host:path> [-o IdentityFile=/root/.ssh/<key>] [-o port=<port>] [-o <any_sshfs_-o_option> ] sshvolume
sshvolume
$ docker volume ls
DRIVER              VOLUME NAME
local               2d75de358a70ba469ac968ee852efd4234b9118b7722ee26a1c5a90dcaea6751
local               842a765a9bb11e234642c933b3dfc702dee32b73e0cf7305239436a145b89017
local               9d72c664cbd20512d4e3d5bb9b39ed11e4a632c386447461d48ed84731e44034
local               be9632386a2d396d438c9707e261f86fd9f5e72a7319417901d84041c8f14a4d
local               e1496dfe4fa27b39121e4383d1b16a0a7510f0de89f05b336aab3c0deb4dda0e
hgarfer/sshfs         sshvolume
```

3 - Use the volume

```
$ docker run -it -v sshvolume:<path> busybox ls <path>
```

## Development

Unit tests (no Docker or sshfs required):

```
$ go test ./...
```

Integration tests build the plugin, start a test sshd container, and mount
real sshfs volumes. They require a Docker daemon:

```
$ go test -tags=integration -run TestIntegrationPlugin -v ./...
```

## About this fork

This repository is a maintained fork of
[vieux/docker-volume-sshfs](https://github.com/vieux/docker-volume-sshfs),
originally written by Victor Vieux. It modernizes the build (Go modules on a
current Go version), replaces the Travis CI shell tests with Go tests running
on GitHub Actions, and tracks current dependency versions. The plugin
behaviour, options, and on-disk state format are unchanged from upstream.

## LICENSE

MIT. See [LICENSE](LICENSE) — original copyright by Victor Vieux retained,
with additional copyright by the fork maintainer.
