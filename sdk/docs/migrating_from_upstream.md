# Migrating from `paultyng/go-unifi`

This guide explains how to migrate from `paultyng/go-unifi` to the SDK now maintained in this repository. The main differences are in client initialization and the expanded controller coverage added by later maintenance work.

## Client Initialization Changes

### `paultyng/go-unifi` style

In the upstream library, client initialization typically looks like this:

```go
client := unifi.Client{}
client.SetBaseURL("https://unifi.localdomain")

// Optional: Configure TLS
if skipTLSVerify {
    httpClient := &http.Client{
        Transport: &http.Transport{
            TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
        },
    }
    jar, _ := cookiejar.New(nil)
    httpClient.Jar = jar
    client.SetHTTPClient(httpClient)
}

// Login is required
err := client.Login(ctx, username, password)
if err != nil {
    return nil, err
}
```

### Current SDK style

The maintained SDK provides a more structured and configurable approach:

```go
// Using API Key (recommended, requires UniFi Controller 9.0.108+)
client, err := unifi.NewClient(&unifi.ClientConfig{
    BaseURL: "https://unifi.localdomain",
    APIKey:  "your-api-key",
})

// OR using username/password
client, err := unifi.NewClient(&unifi.ClientConfig{
    BaseURL:  "https://unifi.localdomain",
    Username: "your-username",
    Password: "your-password",
})

if err != nil {
    log.Fatalf("Failed to create client: %v", err)
}
```

## Key Differences

1. **Client Creation**
   Old code usually built a mutable client struct and configured it through setters.
   The maintained SDK uses `NewClient` with a `ClientConfig` input.

2. **Authentication**
   Upstream relied on username and password with an explicit `Login()` call.
   The maintained SDK supports both API keys and username/password flows.

3. **HTTP Client Customization**
   Upstream code commonly built and attached a custom `http.Client`.
   The maintained SDK exposes transport and round-tripper hooks through `ClientConfig`.

4. **Error Types**
   Older code may rely on `unifi.APIError`.
   The maintained SDK uses `unifi.ServerError`.

5. **Additional Features**
   The maintained SDK adds validation modes, request and response interceptors, and broader compatibility fixes around current UniFi controller behavior.

## Migration Steps

1. Replace imports from `github.com/paultyng/go-unifi` with `github.com/astrawinski/terraform-provider-unifi/sdk`.
2. Replace manual client construction with `NewClient` and `ClientConfig`.
3. If you skip TLS verification today, use `VerifySSL: false` in `ClientConfig`.
4. Remove explicit `Login()` calls unless you intentionally use bare-client initialization.
5. Replace handling for `unifi.APIError` with `unifi.ServerError`.

The rest of your client method usage should remain familiar. For more configuration details, see [configuration](./configuration.md).
