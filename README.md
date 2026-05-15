# sw

A tiny terminal stopwatch. Counts up with millisecond precision until you press Ctrl-C.

## Build

```sh
go build -o sw .
```

## Run

```sh
./sw
```

Press **Ctrl-C** to stop. The final time is printed on its own line.

## Display

The format scales with elapsed time so the display stays compact:

| Elapsed       | Format          | Example         |
| ------------- | --------------- | --------------- |
| Under 1 minute | `S.mmm`         | `7.421`         |
| Under 1 hour   | `M:SS.mmm`      | `3:07.421`      |
| 1 hour or more | `H:MM:SS.mmm`   | `1:03:07.421`   |

The line refreshes in place at 100 Hz via carriage return.
