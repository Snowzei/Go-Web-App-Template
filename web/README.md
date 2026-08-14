# Web / Assets

Here is where the assets live.

This follows the standard best practises for Go web app development, and uses the `embed` library to package these up with the binary. No changes *should* need to be made to `assets.go`, but if you find a reason then that's beyond my scope of intelligence.

### /static/

For storing all your static files. A few have been added, including an example `favicon.ico` to demostrate how they are served.

### /templates/

For storing templates (clearly). I've included a basic `.html` page just to show the gist of how this serves stuff.
