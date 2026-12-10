# http_trace

Sends an HTTP TRACE to `url` and returns the response as a map. Often disabled at the server for security; expect failures against modern endpoints.

## Signature

`http_trace(url: str, *, body: any?, json: any?, headers: map?, query: map?, timeout: int|float|str?, insecure: bool = false) -> { "success": bool, "status_code"?: int, "headers": map, "body"?: any, "error"?: str, "duration_seconds": float }`

## Examples

```rad
r = http_trace("https://api.example.com/resource")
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

**Query:** `query` adds parameters to the URL's query string, encoding keys and values for you, in the map's order and after any query already in `url` (before a `#fragment`). Values may be `str`, `int`, `float` or `bool`, or a list of those, which repeats the key: `query={"tag": ["a", "b"]}` sends `?tag=a&tag=b`.

**Timeout:** `timeout` limits the whole request: connecting, sending, and reading the response. Numbers are seconds; strings take the same duration format as `sleep` (`"500ms"`, `"1.5s"`, `"2m"`). When it runs out, the call returns the usual failure map, with `success` false and an `error` such as `"Request timed out after 2s"`. Without `timeout`, a request waits as long as the server takes. A timeout must be positive.

**Insecure:** pass `insecure=true` to skip TLS certificate verification.
