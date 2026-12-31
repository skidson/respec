# Security Review Reference

- **Input Validation**: Untrusted inputs are validated and sanitized.
- **Injection**: No unescaped shell interpolation, SQL concatenation, or path traversal.
- **Secrets**: No hardcoded API keys, tokens, or credentials.
- **Permissions**: Least-privilege access; no silent privilege escalation.
