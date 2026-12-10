# url_encode

Percent-encodes a string so it can be placed in a URL as a query key or value.

## Signature

`url_encode(_s: str) -> str`

## Examples

```rad
url_encode("a b&c")              // -> "a%20b%26c"
url_encode("x=1/2?")             // -> "x%3D1%2F2%3F"
url_encode("café")               // -> "caf%C3%A9"

url = "https://api.example.com/search?q={url_encode('rock & roll')}"
```

## Category

http

## Notes

Every character except letters, digits and `-`, `_`, `.`, `~` is encoded, including `/`, `&`, `=`,
`?`, `#` and `+`. Spaces become `%20`, not `+`. This matches JavaScript's `encodeURIComponent`.

A URL built with `url_encode` is safe to pass to the `http_*` functions: they leave
already-encoded values as they are rather than encoding them twice. For query parameters,
the `http_*` functions' `query` argument does this encoding for you.
