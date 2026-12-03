YTmeta
======

CL and WEB interface for getting usefull metadata about a given YouTube video.

Features
--------

- Supply YouTube URL and get video metadata.
- Need to provide your own YouTube API key.

Screenshot
----------

![YouTube Metadata Web App](./screenshot.png "YouTube Metadata Web App")

Installation
------------

### Binaries

Download the latest binaries from the [releases page](https://github.com/vlatan/ytmeta/releases).

### From Source

```sh
# CLI
go install github.com/vlatan/ytmeta/cmd/ytmeta@latest

# WEB
go install github.com/vlatan/ytmeta/cmd/ytmeta-web@latest

```

### Docker Image (web app)

```sh
docker pull ghcr.io/vlatan/ytmeta:latest
```

Quick Start
-----------

Use the CLI.

```sh
ytmeta <url>
```

Start the WEB app.

```sh
ytmeta-web
```

Start the WEB app using Docker.

```sh
docker run -e HOST=0.0.0.0 -p 3000:3000 --env-file=.env ghcr.io/vlatan/ytmeta
```

Configuration
-------------

- Export the environment variables defined in [example.env](example.env) before running any of the binaries.
- To run the WEB app using Docker you can supply them inline or by using an `.env` file, like in the example above.

License
-------

[![License: MIT](https://img.shields.io/github/license/vlatan/ytmeta?label=License)](/LICENSE "License: MIT")
