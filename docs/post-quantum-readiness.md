# Post-quantum readiness runbook

This document describes the deployment steps that remain outside the Go application itself. Ephemeral Link uses AES-256-GCM for stored payloads and prefers the standardized TLS 1.3 hybrid group `X25519MLKEM768` for outbound connections.

## 1. Configure the application

Set the outbound TLS policy explicitly:

```env
PQC_TLS_MODE=preferred
```

`preferred` offers `X25519MLKEM768` first and retains `X25519`/P-256 fallback for endpoints that do not support hybrid TLS.

After every endpoint has been verified, a deployment may use:

```env
PQC_TLS_MODE=required
```

In `required` mode, outbound S3, Microsoft, and LDAPS connections fail unless the peer negotiates `X25519MLKEM768`. This is intentionally a deliberate availability/security tradeoff.

## 2. Run the built-in local handshake test

The repository includes a real TLS 1.3 client/server handshake test for the strict policy. Run it with:

```sh
go test ./internal/transport -run TestRequiredTLSNegotiatesHybridLocally -v
```

A passing test proves that the deployed Go toolchain can negotiate `X25519MLKEM768` locally. It does not prove that a separate reverse proxy, cloud endpoint, or directory server supports the group.

## 3. Configure the public reverse proxy

The Go application listens on plain HTTP inside the private application network. The public reverse proxy is responsible for HTTPS, certificates, and client-facing key exchange.

Configure the proxy to:

- Require TLS 1.3 for high-assurance deployments.
- Prefer `X25519MLKEM768` where supported.
- Keep classical fallback explicit if legacy clients must be supported.
- Avoid disabling TLS 1.3 hybrid groups through a custom curve/group allowlist.
- Keep certificates and certificate-signature policy aligned with the proxy's supported PQ/hybrid deployment profile.
- Continue forwarding only the proxy's trusted client-address headers to the application.

The exact configuration is proxy-version dependent. Do not copy a curve name into a proxy that does not document support for it; upgrade the proxy or TLS provider first.

## 4. Verify the public endpoint

Run this from a client with an OpenSSL build that supports the hybrid group:

```sh
openssl s_client \
  -connect links.example.com:443 \
  -servername links.example.com \
  -tls1_3 \
  -groups X25519MLKEM768
```

Inspect the output for the negotiated TLS group. A classical-only result such as `X25519` does not provide post-quantum key exchange for that connection.

Repeat the test from each supported client/network path. A proxy may negotiate different groups based on client capabilities.

## 5. Verify outbound dependencies

Before setting `PQC_TLS_MODE=required`, test each endpoint from the application network:

- S3-compatible endpoint
- `login.microsoftonline.com`
- `graph.microsoft.com` when Graph mail is enabled
- The configured `ldaps://` Active Directory endpoint when AD login is enabled

Use the endpoint's supported TLS groups or an equivalent provider-specific diagnostic. A successful TCP or HTTPS request alone does not prove that hybrid key exchange was negotiated.

A safe rollout is:

1. Run with `PQC_TLS_MODE=preferred`.
2. Verify application functionality and collect negotiated-group evidence from the proxy/provider diagnostics.
3. Test every enabled endpoint for hybrid support.
4. Change to `PQC_TLS_MODE=required` in a staging environment.
5. Exercise S3 storage, Microsoft login/mail, and LDAPS login as applicable.
6. Promote the setting only after the staging smoke tests pass.

## 6. Microsoft Entra signing limitation

Ephemeral Link currently accepts only Microsoft Entra JWTs signed with RSA `RS256` and RSA JWKS keys. This is intentionally strict and must not be changed to accept arbitrary algorithms.

RSA signatures are not post-quantum secure. The application cannot convert Entra signatures to a PQ signature scheme because it does not control Microsoft's signing keys. Migration requires Microsoft Entra to publish a supported PQ or hybrid JWT signing algorithm and JWKS representation.

Until provider support is available:

- Keep access tokens short-lived.
- Protect token acquisition and JWKS retrieval with TLS 1.3 hybrid key exchange where available.
- Keep issuer, audience, nonce, expiry, and algorithm checks enabled.
- Monitor Microsoft Entra release and security documentation for a supported migration path.

## 7. Operational record

For each production environment, record:

- Reverse proxy and TLS provider versions
- Certificate and signature algorithm policy
- Public endpoint negotiated group tests
- S3, Microsoft, and LDAPS negotiated group evidence
- The selected `PQC_TLS_MODE`
- Any approved classical fallback and its compatibility justification
- The date and owner for revalidation after proxy, Go, cloud, or identity-provider upgrades
