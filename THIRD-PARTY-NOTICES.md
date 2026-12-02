# Third-party notices

Omnisnap is licensed under the
[GNU Affero General Public License v3](LICENSE.txt), or (at your option) any
later version. Some of what it ships, and some of its development tooling,
comes from others and keeps its own license:

- [In every binary](#in-every-binary): the Go modules linked into `omnisnap`.
- [On omnisnap.org](#on-omnisnaporg): the fonts the website serves.
- [Agent skills](#agent-skills): development tooling, not part of the binary,
  the packages or the website.

## In every binary

The `omnisnap` binary, in the release assets and in the npm and PyPI packages,
links these modules. `go list -deps ./cmd/omnisnap`, run with `GOOS` set to
`linux`, `darwin` and `windows`, is the check: every module outside the Go
standard library is listed here.

### Go standard library

- Source: <https://go.dev/>
- Includes the `golang.org/x/crypto`, `golang.org/x/net`, `golang.org/x/sys`
  and `golang.org/x/text` packages that the standard library vendors
- License: BSD-3-Clause

```
Copyright 2009 The Go Authors.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google LLC nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

### github.com/coder/websocket

- Source: <https://github.com/coder/websocket>
- Version: `v1.8.15` (`go.mod`)
- License: ISC

```
Copyright (c) 2025 Coder

Permission to use, copy, modify, and distribute this software for any
purpose with or without fee is hereby granted, provided that the above
copyright notice and this permission notice appear in all copies.

THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES
WITH REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF
MERCHANTABILITY AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR
ANY SPECIAL, DIRECT, INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES
WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR PROFITS, WHETHER IN AN
ACTION OF CONTRACT, NEGLIGENCE OR OTHER TORTIOUS ACTION, ARISING OUT OF
OR IN CONNECTION WITH THE USE OR PERFORMANCE OF THIS SOFTWARE.
```

### golang.org/x/sys

- Source: <https://go.googlesource.com/sys>
- Version: `v0.50.0` (`go.mod`), linked into the Windows builds only
- License: BSD-3-Clause, the same text as the Go standard library's above

## On omnisnap.org

### IBM Plex Sans and IBM Plex Mono

- Source: `@ibm/plex-sans` 2.0.0 and `@ibm/plex-mono` 2.5.0
  (<https://github.com/IBM/plex>)
- Paths: `site/fonts/*.woff2`
- Modifications: none; these are the packages' own Latin-1 WOFF2 files
  (`fonts/split/woff2/`)
- License: SIL Open Font License 1.1, Copyright © 2017 IBM Corp. with Reserved
  Font Name "Plex". The full text is
  [`site/fonts/OFL.txt`](site/fonts/OFL.txt), which the website serves beside
  the fonts.

## Agent skills

Two sets of agent skills are vendored so that a contributor's tooling works out
of the box. They are plain Markdown instruction files, kept once in
`.agents/skills/` (read by OpenCode and other agents). Each entry in
`.claude/skills/` is a symlink to the same directory there, so Claude Code reads
the same files. `skills-lock.json` pins the addyosmani set to its source
commits and hashes.

### addyosmani/agent-skills

- Source: <https://github.com/addyosmani/agent-skills>
- Commit: `39b723ceebf81474d0557c1fecd01eddab585563`
- Paths: `.agents/skills/<name>/` for the 25 skills listed in
  `skills-lock.json`; `.claude/skills/<name>` is a symlink to each
- Modifications: none

```
MIT License

Copyright (c) 2025 Addy Osmani

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

### OpenSpec skills

- Source: <https://github.com/Fission-AI/OpenSpec>
- Paths: `.agents/skills/openspec-*/` (names starting with `openspec-`,
  installed by the OpenSpec CLI); `.claude/skills/openspec-*` are the CLI's
  symlinks to them
- Modifications: none

```
MIT License

Copyright (c) 2025 FISSION AI INC

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```
