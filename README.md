# retryget

A small study of retry behaviour for HTTP GET: a list of URLs is fetched in order, each request retried with capped exponential backoff until it succeeds or the attempt budget runs out.

The default budget is four attempts with a 250 ms base delay, a 4 s cap and 20% symmetric jitter, which keeps a batch of endpoints from retrying in lockstep.

```
retryget urls.txt --attempts 4
```

Input is one URL per line; blank lines and lines starting with `#` are skipped. Exit status is 0 when every URL returned 2xx, 1 when any failed, and 2 for flag or file errors. Run the tests with `go test ./...`.
