# Configs
This is where you can store your config files. I have opted for `.json` format, however you can easily replace this with whatever you like. See the [config parsing scripsts](/internal/config/README.md) for more information on this.

### Structure

The way the system is currently set up is to use the following settings:
```json
{
  "server": {
    "host": "0.0.0.0",
    "port": 443
  },
  "logging": {
    "writeLogs": true,
    "logFilePath": "/var/log/webapp/webapp.log"
  }
}
```
This is a very basic configuration setting to get you started, and was basically made to have all the stuff that _I_ would put in as a standard.
