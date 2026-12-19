# Releasing

Releases are driven by the commit messages on `main`. Nobody edits a version
number by hand.

## Who commits

Commits you make in this repository are authored and committed as
`M4h45amu7x <89692002+M4h45amu7x@users.noreply.github.com>`. Never pass
`-c user.name` or `-c user.email` to `git commit`, and never set `GIT_AUTHOR_*`
or `GIT_COMMITTER_*`. The config here is already correct, and overriding it on
the command line is the mistake this rule exists to prevent.

Other names appear in the log and are expected. The owner's account also
commits under a second display name on the same `89692002+M4h45amu7x` address,
a merge made in GitHub's web interface is committed as
`GitHub <noreply@github.com>`, and release-please commits as
`github-actions[bot]`. Identity here is the address; the display name varies.

The `pre-commit` hook that enforces the rule lives in a working clone, not in
CI, because commits reach `main` by routes that never touch one.

## What a release note carries

A `BREAKING CHANGE:` footer is lifted into its own ⚠ heading in `CHANGELOG.md`,
so it is text a customer reads. It carries what a reader acts on: what broke,
whether it touches them, the exact error they will see, and the reassurance when
most readers are unaffected.

How the break was measured belongs in the pull request instead. Which project the
measurement ran in, and the counter-probe behind it, are written for a reviewer:
where a test ran does not change a reader's answer, and "counter-probe" is our
review vocabulary, not theirs.

The test is not "no evidence in a note" but "nothing a reader cannot act on",
and it is applied clause by clause rather than note by note, because one
sentence can hold both. A clause naming which call still behaves the old way is
a counter-probe by shape, and a reader holding that call needs it. A clause
saying the finding was measured rather than argued is methodology defending
itself, and goes to the pull request.

The copy inside a published package is frozen at that version and cannot be
corrected. The GitHub release page can be: release-please publishes it from the
same text, and `tools/sdk-gate/sdk-release-wording.py --apply` rewrites it, but
editing a published release needs pm's approval every time. So part of a wrong
note stays wrong for good and the rest costs an approval round, which is why it
has to be right before it ships.

## How it works

1. Every merge to `main` updates a release pull request, opened by
   release-please. It works out the next version from the Conventional Commits
   since the last release, writes `CHANGELOG.md` and bumps the `Version`
   constant in `client.go`.
2. Merging that pull request tags `vX.Y.Z` and publishes a GitHub Release.
3. The release triggers `publish.yml`, which waits for the checks on that exact
   commit, checks the tag against the `Version` constant, runs the tests again,
   warms the module proxy so the first `go get` is fast, and attaches the module
   zip to the release.

There is nothing to publish and no token anywhere: the Go module proxy and
pkg.go.dev read the tag straight from this repository.

`feat:` gives a minor bump, `fix:` a patch, and a `!` or a `BREAKING CHANGE:`
footer a major one. Before 1.0.0 a breaking change bumps the minor.

## Things to know

- Allow GitHub Actions to create pull requests in the repository settings, or
  release-please cannot open its release pull request.
- A published tag is immutable in the proxy cache. A bad release cannot be
  replaced: cut the next patch and add a `retract` directive to `go.mod`.
- Major version 2 and up needs the suffix in both the module path and the tag,
  `github.com/Checkslip/sdk-go/v2` and `v2.0.0`.

## The release pull request

It is opened by release-please with `GITHUB_TOKEN`, and a pull request opened
that way raises no events, so it gets no checks of its own. Two things follow,
and both have caught someone out:

- GitHub still records a CI run and a Commits run for the release branch that
  **start no jobs at all**: no steps, no logs, conclusion failure. They block
  nothing. The suite is run against that branch by the `verify-release-pr` job
  in `release-please.yml`, and `report-release-pr` posts that result as the
  **Release PR verified** check on the branch head. It then tries to approve
  the empty runs, which is what those runs are waiting for, and deletes them
  if the workflow token cannot approve its own runs. Either way it only ever
  touches a run whose job count is zero. Read that check.
- If you edit the release branch by hand, for example to add a line to
  `CHANGELOG.md`, the commit subject still has to be a Conventional Commit:
  `commits.yml` reads **every** commit in the pull request, and on this host
  `--amend` and force-push are blocked, so a plain-sentence subject cannot be
  repaired afterwards. Use `docs:`, which is hidden from the changelog. After
  an edit, run the **Release please** workflow by hand (`workflow_dispatch`
  with an empty input) so the branch is verified and reported again.

## After publishing, make the release page match the changelog

**The GitHub release page is composed from the commits when the release is
published, not from `CHANGELOG.md`.** So every hand edit to the changelog
reaches the file on `main` and the copy inside the published package, and
**does not reach the page a customer opens**. This has bitten three releases:

- rust v0.14.0: wording the proofreader had rejected was still on the page
  minutes after the corrected text shipped inside the crate.
- go v0.11.0: the page showed only the subject `carry every promised field,
  and let a null bank be nil`. The whole breaking-change explanation, including
  the sentence saying that code reading `Bank.Code` without checking `kind`
  now panics, existed only in the file. A `feat!` subject gives the changelog
  nothing but that subject, so the explanation had been added by hand.
- php v0.11.0: the page held 267 bytes against the changelog's 1989, and the
  only entry on it was a `docs:` line about this very file. The six fields the
  release added and the wallet wording fix were not on the page at all, because
  release-please could not see the commits (they sat behind a release tag) and
  the entries had been written by hand.

So treat this as part of releasing, not as a precaution:

```sh
python3 ../scripts/sdk-release-wording.py --sync . Checkslip/sdk-go <tag>
# add --apply to write the changelog text to the page
```

It refuses if `published_at` moves, which it must not: editing a release body
does not re-notify people watching releases, and that is what makes correcting
an old page cheap. Editing a published release still needs pm's approval each
time.

The same script gates the wording of a release before it is published
(`--pending <repo> --ref <release branch>`) and of every published release
body (`--published`). Both take `--control`, which plants a line the gate is
known to reject and fails if the gate stays quiet: a zero from a gate that was
reading the wrong place means nothing. Point `--ref` at the **release branch** —
the section about to be published is there, and a main checkout gates the
previous release and reports a cheerful green.

Two steps, not one. `--sync` proves the page and the changelog agree. It does
not prove either is right: the same wrong sentence in both reads as a clean
run, and that is not hypothetical, because an in-house version number no
customer can see once sat in a changelog and a release body in perfect
agreement. So run the wording gate on the text, then make the page match it.
Neither step stands in for the other.

## Work customers do not care about is `chore:` or `ci:`

`quiet the example's linter` reached a release page under **Bug Fixes** because
it was committed as `fix:`. Nothing is wrong with the sentence; it is simply
not about the customer, and a release page is for them.

The type decides the surface, so it is decided when the commit is written, not
when the release is read:

- `feat:` `fix:` `perf:` reach the changelog and the release page. Write them
  for someone who uses the package and does not work on it.
- `chore:` `ci:` `test:` `refactor:` do not, in js, go and rust. House work
  belongs in these.
- In **php** `chore:` is printed, under "Miscellaneous Chores", so house work
  there goes in `ci:` or `test:` instead. The `commit-msg` hook knows this
  difference and gates php's `chore:` subjects for that reason.

A `BREAKING CHANGE:` footer reaches the page whatever the type is, so it is
gated in every repository regardless.
