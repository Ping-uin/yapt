# yapt
yet another pomodoro timer

## Build

```sh
CGO_ENABLED=0 go build -o pomo ./src
```

`CGO_ENABLED=0` produces a statically linked binary, so it keeps working
after system updates (e.g. on NixOS, where the glibc path can change).
