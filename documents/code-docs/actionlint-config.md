# (AHZN) .github/actionlint.yaml

Configuration for [actionlint](https://github.com/rhysd/actionlint), the workflow linter run before every workflow
change is pushed. It declares `dokploy`, the custom label shared by the organization's self-hosted
runners (`dokploy-runner-1` to `-4`); without it actionlint rejects `runs-on: [self-hosted, dokploy]`.

Run it with the image `rhysd/actionlint:1.7.7`, already pulled on `dev01`:
`docker run --rm -v "$PWD:/repo" -w /repo rhysd/actionlint:1.7.7 -no-color` (the image includes shellcheck, which
checks the `run:` scripts).
