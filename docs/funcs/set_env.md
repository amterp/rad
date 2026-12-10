# set_env

Sets an environment variable for the rest of the script and every command it runs afterward.

## Signature

`set_env(_var: str, _value: str) -> error?`

## Examples

```rad
set_env("API_URL", "https://staging.example.com")
print(get_env("API_URL"))      // -> "https://staging.example.com"
set_env("RETRIES", str(3))     // -> values are strings; convert others with str()
```

## Category

system

## Notes

Overwrites the variable if it is already set. The change is visible to `get_env` and to shell
commands the script runs later, but not to the shell that started the script.

Returns an error if the name is empty or contains `=` or a NUL character.
