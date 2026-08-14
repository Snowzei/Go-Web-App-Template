# Config Parsing

This is a basic config parsing system for `.json` files specifically.

`Load()` will load a config file from the command line returning a `Config` object, and `Get()` will retrieve the value you want.

With `Get()`, you pass two parameters:
- `name` - the name of the value you want to get
    - Bare in mind this is json so for nested values use dot-seperated names
- `fallback` - a value to use if `name` isn't found

If you wish to use something else, like `.yaml` or `.ini`, then just rewrite this using something like `go.yaml.in/yaml/v4` or `gopkg.in/ini.v1` (I use `.json` so I wrote it for `.json`)

Another option of course is to look at [my very swanky config parser](https://github.com/Snowzei/NAFI)...
