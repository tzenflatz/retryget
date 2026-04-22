# retryget

A small study of retry behaviour for HTTP GET: a list of URLs is fetched in order, each request retried with capped exponential backoff until it succeeds or the attempt budget runs out.

The default budget is four attempts with a 250 ms base delay, a 4 s cap and 20% symmetric jitter.

```
retryget urls.txt --attempts 4
```

Run the tests with `go test ./...`.
