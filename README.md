<div align="center">
  <img src=".asset/logo.svg" alt="rexreview logo" width="160">
  <h1>rexreview</h1>
  <p>
    <i>Review what your coding agent changed, without leaving <a href="https://www.superlogical.com/rex">Rex</a>.</i><br>
    Think <a href="https://github.com/persiyanov/herdr-reviewr">herdr-reviewr</a>, but for Rex.<br>
    A fork of <a href="https://github.com/rednafi/rexdiff">rexdiff</a> by Redowan Delowar, with support for submodules.
  </p>
  <p>
    <a href="https://github.com/dimasorik/rexreview/actions/workflows/ci.yml"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/dimasorik/rexreview/ci.yml?branch=master&style=flat-square&label=ci"></a>
    <img alt="macOS" src="https://img.shields.io/badge/macOS-arm64%20%7C%20amd64-8b4cf7?style=flat-square">
    <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/license-MIT-ff5a3c?style=flat-square"></a>
  </p>
  <br>
  <p>
    <b>
      <a href=".doc/user.md">User guide</a>
      &nbsp;·&nbsp;
      <a href=".doc/arch.md">Architecture</a>
      &nbsp;·&nbsp;
      <a href=".doc/dev.md">Development</a>
      &nbsp;·&nbsp;
      <a href=".doc/test.md">Tests</a>
    </b>
  </p>
</div>

<p align="center">
  <img src=".asset/demo.webp" alt="An agent edits a Go file. rexreview opens beside it, two comments go to the agent, and the agent fixes both.">
</p>

## Why

- The diff opens in a Rex pane beside the agent, so you don't switch apps.
- The last-turn scope shows only what the agent changed in its most recent turn.
- Press `s` and rexreview pastes your comments into the agent's input, each with its file
  and line.

## Install

```sh
brew tap dimasorik/rexreview https://github.com/dimasorik/rexreview
brew trust dimasorik/rexreview
brew install --cask rexreview
rexreview install
```

With Go, use `go install github.com/dimasorik/rexreview/cmd/rexreview@latest`, then run
`rexreview install`.

If rexdiff is installed too, run `rexdiff uninstall` first: both use Shift+Cmd+R.

Then press <kbd>Shift</kbd>+<kbd>Cmd</kbd>+<kbd>R</kbd> next to an agent.
