# diskguard-cli

Fail a command when a mount crosses a usage line. One statfs call, one exit
code, no daemon and no history file.

## Why

Cron jobs and deploy scripts keep writing until the disk is gone. Put a cheap
gate in front of them:

    diskguard /var --max 85

Exit 0 is under the line, 1 is over it, 2 means the check itself failed.

## Behavior

- Used percent is blocks minus bavail over blocks, so reserved space counts as
  unavailable, which is what the writer will see.
- `--max` defaults to 85 and must sit inside 0..100; bad values exit 2 before
  any syscall is attempted.
- `--json` prints a versioned envelope with one check per run.
- Exactly one path argument is accepted today. Loop in the shell if you need
  more than that.

## Sample

    $ diskguard --json --max 90 /var
    {
      "version": 1,
      "ok": false,
      "checks": [
        {
          "mount": "/var",
          "used_pct": 93.41,
          "max_pct": 90,
          "exceeded": true
        }
      ]
    }

## Caveats

- Single sample. No smoothing, no alerting, no retention.
- statfs layouts are platform specific; Linux is the tested target.
- Percentages are a hint on filesystems that reserve blocks differently.

## Tests

    go test ./...
