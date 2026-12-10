# Knox Dev Client

This is a development/testing client for Knox. It demonstrates how to interact with a Knox server.

## Security Configuration

For security reasons, this client no longer contains hardcoded certificates or private keys. Instead, it loads credentials from files using environment variables.

### Required Environment Variables

1. **`KNOX_CLIENT_CERT`** - Path to the client certificate file (PEM format)
2. **`KNOX_CLIENT_KEY`** - Path to the client private key file (PEM format)
3. **`KNOX_INSECURE_SKIP_VERIFY`** - Set to `"true"` to disable TLS certificate verification (development/testing only)

### Example Usage

```bash
# Set up certificate paths
export KNOX_CLIENT_CERT=/path/to/client.crt
export KNOX_CLIENT_KEY=/path/to/client.key

# For development/testing environments only: disable TLS verification
# WARNING: Never use this in production!
export KNOX_INSECURE_SKIP_VERIFY=true

# Run the dev client
./dev_client
```

### Production Considerations

**NEVER** use `KNOX_INSECURE_SKIP_VERIFY=true` in production environments. This disables certificate verification and makes the connection vulnerable to man-in-the-middle attacks.

For production use:
- Always use valid, signed certificates
- Keep private keys secure and never commit them to version control
- Ensure TLS certificate verification is enabled
- Use proper key management practices

### Migration from Previous Versions

Previous versions of this client had hardcoded example certificates and keys embedded in the source code. These have been removed for security reasons. If you were using the old hardcoded credentials, you'll need to:

1. Extract the certificate and key to separate files
2. Set the environment variables to point to these files
3. Explicitly set `KNOX_INSECURE_SKIP_VERIFY=true` if you need to skip TLS verification (development only)
