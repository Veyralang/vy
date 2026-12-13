# Security Policy

## Supported Versions
| Version | Supported          |
| ------- | ------------------ |
| 0.1.x   | :white_check_mark: |

## Reporting a Vulnerability
Please do not open public GitHub issues for security vulnerabilities.
Instead, report vulnerabilities responsibly to the maintainers with:
- A description of the vulnerability and affected component (`compiler`, `runtime`, `std`, or `cli`).
- Steps to reproduce or a minimal `.vy` proof-of-concept.
- Potential impact assessment.

## Security Principles in Veyra
- Compiler inputs are bounded and validated; malformed `.vy` files must produce diagnostics, never silent corruption.
- `veyra.toml` and package operations do not execute arbitrary install scripts.
- Unsafe FFI (`extern "C" fn` and `Ptr`) is explicitly marked and documented.
