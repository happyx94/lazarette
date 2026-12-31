# Contributing

Bug reports and pull requests are welcome.

- Open an issue first for anything bigger than a small fix.
- Keep it standard library only.
- Every new method needs a unit test with an `httptest` server that checks the
  request path, method and body, and the response decoding.
- If you add or change an endpoint, check it against the proxy source or its
  `/openapi.json` for the version in CI, and add it to the integration test.
- Run before sending:

```sh
gofmt -l .
go vet ./...
go test -race ./...
```

Integration tests need a proxy with a database; see the README.

By contributing you agree that your work is licensed under Apache-2.0.
