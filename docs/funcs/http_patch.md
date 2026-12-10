# http_patch

Sends an HTTP PATCH to `url` and returns the response as a map. Use `body` for raw payloads or `json` for automatic JSON serialisation.

## Signature

`http_patch(url: str, *, body: any?, json: any?, headers: map?, insecure: bool = false) -> { "success": bool, "status_code"?: int, "headers": map, "body"?: any, "error"?: str, "duration_seconds": float }`

## Examples

```rad
r = http_patch("https://api.example.com/resource")
if r.success:
    print(r.body)
```

## Category

http

## Notes

**Response map keys:**

- `success: bool` - whether the request succeeded.
- `duration_seconds: float` - total request time.
- `status_code?: int` - present when a response was received.
- `headers: map` - response headers.
- `body?: any` - response body, JSON-decoded when possible.
- `error?: str` - error message when `success` is false.

**Body vs JSON:** `body` is sent as-is; `json` is JSON-serialised and sets `Content-Type: application/json` unless `headers` already sets a Content-Type. The two are mutually exclusive.

**Insecure:** pass `insecure=true` to skip TLS certificate verification.
