# hostfacts-dpkg

hostfacts-dpkg prints the packages dpkg knows on the local Debian or Ubuntu
host as one record of the form [hostfacts](https://github.com/zinrai/hostfacts)
prints, so that it can be concatenated with hostfacts' records.

The packages are those `dpkg-query -W` reports, the interface dpkg offers to
scripts. hostfacts-dpkg reports facts only: it does not judge whether a
package is outdated or vulnerable, and does not send or store its output.

## Requirements

- Debian, Ubuntu or another system that uses dpkg, on amd64
- `/etc/machine-id`, which systemd maintains

Root privileges are not needed.

## Installation

Download a package or the binary from
[Releases](https://github.com/zinrai/hostfacts-dpkg/releases).

## Usage

```bash
$ hostfacts-dpkg
```

Print the version:
```bash
$ hostfacts-dpkg -version
```

- `-output FILE`: write to FILE instead of stdout. FILE is replaced in one
  rename, so a reader sees the previous run or this one, never a part; when
  the run fails, FILE is left as it was. It is created with mode 0644.

Merged with hostfacts' records, the examples here use `jq`:

```bash
$ { sudo hostfacts; hostfacts-dpkg; } > "$(hostname).jsonl"
$ jq -r 'select(.kind == "dpkg") | .data.packages[] | select(.status == "install ok installed") | .name' "$(hostname).jsonl"
```

## Output

One line, a record:

```
{"kind":"dpkg","kind_version":1,"host":"node01","machine_id":"0123456789abcdef0123456789abcdef","generated_at":"2026-12-01T10:26:31Z","producer":"hostfacts-dpkg","producer_version":"1.2.3","data":{"packages":[...]}}
```

Two schemas (JSON Schema 2020-12) define it, and the tests check the record
against both. Each stands alone.

- [record.schema.json](record.schema.json): the form of a record, copied
  from hostfacts v0.4.0 and shared with every producer.
- [hostfacts-dpkg.schema.json](hostfacts-dpkg.schema.json): that form
  narrowed to the kind `dpkg`, with its `data`.

Every package dpkg records is listed, whatever its state, with its status as
dpkg reports it; which states count as installed is the consumer's decision.

`host` and `machine_id` are read as hostfacts reads them, so the record joins
with hostfacts' records of the same host.

Within `kind_version` 1, properties of `dpkg` are only added; removing or
renaming one, or changing what it means, raises it. How to read records over
the years is described in
[hostfacts](https://github.com/zinrai/hostfacts#reading-records-over-the-years).

## License

This project is licensed under the [MIT License](./LICENSE).
