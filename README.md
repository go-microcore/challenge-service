# Microcore Challenge Service

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

> **⚠️ Release Candidate — Not Production Ready**
>
> This project is currently in Release Candidate (RC) status and is not yet recommended for production use. The core architecture and public APIs are established, but the project is still undergoing production hardening, including further testing, operational validation, and refinement of edge cases. The current release is intended for evaluation, development, experimentation, and early adoption. Production readiness is planned for a future stable release.

Challenge Service provides shared domain logic and infrastructure for Microcore Challenge services. It centralizes common components, persistence adapters, and reusable internal services, ensuring consistent implementation across Challenge components without coupling them to each other.

## Features

- Shared domain logic
  - Reusable domain components for Challenge services
  - Consistent business rules across Challenge components
- Database
  - Common persistence adapters
- Infrastructure
  - Reusable internal services and utilities
  - Shared infrastructure components
- Architecture
  - No network or transport-specific implementation
  - No dependency on Challenge service implementations
  - Designed to be shared by Challenge services

## Documentation

[https://microcore.dev/services/challenge/service](https://microcore.dev/services/challenge/service)

## License

This project is licensed under the terms of the [MIT License](LICENSE).

Copyright © 2026 Microcore
