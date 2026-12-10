# unset_env

Removes an environment variable for the rest of the script and every command it runs afterward.

## Signature

`unset_env(_var: str) -> error?`

## Examples

```rad
unset_env("HTTP_PROXY")
print(get_env("HTTP_PROXY"))   // -> ""
```

## Category

system

## Notes

Unsetting a variable that is not set does nothing. Like `set_env`, the change does not reach the
shell that started the script.

Returns an error if the name is empty or contains `=` or a NUL character.
