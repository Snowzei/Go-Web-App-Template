# Server

These files are what will actually _run_ the webapp.

### Handlers

This will serve your `html`, `css`, `js` (and so on) files. This uses the `embed` package to package the files hosted onto the web app _with_ the binary, so there is no need to store these alongside your binary.

> Note: If you're super fancy, and far better at coding than me you may want to *not* do this, so that you can have the option for the user to set custom themes to your web app. I have not thought of this, but if that is the case removing the `staticFS` references and serving up a filepath may be better for you.

Given the example in the code:

```go
mux.HandleFunc("/", pageHandler("/", "templates/index.html"))
```

This will create a handler funcion for `"/"` (obviously) and serve up the file at `templates/index.html`. Why mention this? Well this is worth noting as this is the filepath in `embed` and thus the filepath to the directory will not need to change, granted all files *are* in `web/templates/`.

To serve more, simply repeat this line for each page. For example:
```go
mux.HandleFunc("/", pageHandler("/settings", "templates/settings.html"))
```

#### API Endpoints
These are deliberately seperate, but still easy to manage. Including one is just adding it's handler function:
```go
mux.HandleFunc("/healthz", api.HealthzHandler)
```
The API package is already imported. For more info on this, go to [the API docs](/internal/api/README.md)

### Server

I've opted for (apparenlty best practise) server objects with their own `Start` and `Shutdown` functions. It also has the benefit of having it's own `slog` logger, so logs can be passed through that.

#### TLS?
If you want to serve TLS, this is a very easy change. In the server's `Start` function, you will see this:

```go
func (s *Server) Start() error {
	s.logger.Info("starting server", "addr", s.httpServer.Addr)

	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}
```

To change this to serve TLS,

```go
func (s *Server) Start(certFilePath string, keyFilePath string) error {
	s.logger.Info("starting server", "addr", s.httpServer.Addr)

	if err := s.httpServer.ListenAndServeTLS(certFilePath, keyFilePath); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}
```
This will then serve on `https://` - obviously you will have to supply the cert/key files. I did not include this by default as I usually serve webapps behind a proxy.
