# Security policy

## Supported versions

DJL Stream has no packaged releases yet. Fixes go to the `develop` branch, so stay up to date with it.

## Where to report

Please do not open a public issue or pull request for a vulnerability.

Use [private vulnerability reporting](https://github.com/Anthonysu798/djl-stream/security) on GitHub if it is available on this repository. If it is not, contact the maintainer through their [GitHub profile](https://github.com/Anthonysu798) and ask for a private channel, without including the details.

Include the version or commit, steps to reproduce the issue, its potential impact, and any proof of concept that helps explain the report.

## In scope

- The DJL Stream server, viewer and admin interfaces, bundled APIs, chat, federation, authentication, and streaming features on the current `develop` branch.
- Vulnerabilities in third-party dependencies that can be exploited through DJL Stream.

## Out of scope

- Independently operated servers and the content they stream. Contact that server's operator instead.
- Expected actions available to an authorized server administrator that do not cross a security boundary.
- Self-XSS, best-practice suggestions, or automated scanner output without a reproducible security impact.
- Social engineering, phishing, physical attacks, denial-of-service testing, and high-volume automated scanning.

Please allow time for the issue to be investigated and fixed before sharing it publicly.
