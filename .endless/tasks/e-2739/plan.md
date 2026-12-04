# Plan: release go-goutil v0.1.0

go-goutil has never been tagged. Tag its root module at what origin/main holds now, so gomion can require it by a published version.

- Release the root module as v0.1.0 by running go-goutil's Release workflow (module `root`, version `v0.1.0`) with `gh workflow run`. Don't create the tag by hand. v0.1.0 is the first pre-v1 release.
- Before running it, confirm that `just ensure-valid` passes with `GOWORK=off` on main, that main matches origin/main, and that go.mod requires only published versions (go-dt v0.7.2, go-dt/dtx v0.3.0) with no replace.
- The Release workflow requires a passing Test run for the commit; if none exists, run the Test workflow first.
- Watch the workflow until it finishes, and confirm that the `v0.1.0` tag and GitHub release exist and that `go list -m github.com/mikeschinkel/go-goutil@v0.1.0` resolves through the module proxy.
- Only the root module is released; the test module is not published.
