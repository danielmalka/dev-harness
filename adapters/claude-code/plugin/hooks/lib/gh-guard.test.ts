import { expect, test } from 'claude-code/testing'
import { cloneAsk, ghAsked, ghWriteVerb } from './gh-guard.ts'

// PRD-027 R2. Remote writes: any string verb.
const writes = [
  // base set
  'gh pr merge 1 --squash', 'gh pr merge --help', 'cd x && git push', 'GH_TOKEN=t gh pr comment 1 -b hi',
  'gh api -X POST repos/o/r/issues/1/comments', 'gh api repos/o/r/issues/1/comments -f body=hi',
  'gh api repos/o/r/pulls/1 -iXPUT', 'gh api repos/o/r/pulls/1 --method PUT', 'gh api -iXPOST repos/o/r/issues/1/comments',
  'gh api -pfbody=hi repos/o/r/issues/1/comments', 'gh api -H "X-HTTP-Method-Override: PUT" repos/o/r/pulls/1/merge',
  // regression set from the review rounds
  'git status; gh pr merge 1', 'echo "$(true; gh pr merge 1)"', `echo "$(git -c 'user.name=a;b' push)"`,
  `git -c 'user.name=a;b' push`, "echo $'it\\'s'; gh pr merge 1", 'g\\it push', '\\git push', 'git \\\npush',
  'echo `g\\\\it push`', 'echo `g\\\\h pr merge 1`', 'g\\\\it push',
  'sudo -u x gh pr merge 1', 'env -u VAR gh pr merge 1', 'env -u git gh pr merge 1', 'env -u git git push',
  'timeout 30 git push', 'nohup git push', 'nice -n 5 git push', 'time git push', 'xargs gh pr merge 1',
  'stdbuf -oL git push', 'setsid git push',
  '{ git push; }', '! git push', 'if x; then git push; fi', 'for i in 1 2; do gh pr merge 1; done', 'x || true; else git push',
  '>/dev/null gh pr merge 1', '<(gh pr merge 1)', 'tee >(gh pr merge 1)', 'gh.exe pr merge 1', 'git.exe push',
  'bash -c "git push"', 'git push>out.txt', 'gh pr merge>out.txt', 'find . -exec git push \\;',
  'find . -execdir gh pr merge 1 {} +', 'watch -n 1 git push', 'script -qc "git push" /dev/null', 'parallel git push ::: a',
  'flock /tmp/l git push', 'chronic git push', 'ssh host git push', 'git send-pack', 'git subtree push --prefix d origin main',
  'git p4 submit', 'git svn dcommit', 'git -c alias.p=push p', 'git config --global alias.p push && git p',
  'gh alias set x y', 'gh auth status -t', 'gh auth status --show-token', "rg --pre 'git push' x .",
  "ag --pager 'gh pr merge 1' x", "echo 'a && git push'",
  // round 4: value flags, auth status flags, word boundaries, dash forms
  'gh api repos/o/r --jq -R --method=DELETE', 'gh api repos/o/r --repo --method=DELETE', 'gh api repos/o/r --jq',
  'gh api repos/o/r -R o/r', 'gh pr view 1 -R', 'gh auth status --show-token=true', 'gh auth status -t=true',
  'gh auth status -at', 'gh auth status -h', 'gh auth status -R o/r', 'gh auth -R o/r status',
  "git -c core.sshCommand='gh pr merge 1 #' fetch", "git --upload-pack='gh pr merge 1 #' fetch x",
  'GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=alias.p GIT_CONFIG_VALUE_0=push git p', '$(git --exec-path)/git-push',
  'git-push', 'git-send-pack x', 'git-subtree push', 'git-p4 submit', 'git-svn dcommit', 'x=gh pr merge 1', 'echo gh',
  "grep -n 'gh;' README.md", 'git log --grep=push', 'npm run x-gh', 'git --upload-pack=gh fetch x', 'echo gh)',
  // other gh families
  'gh issue close 3', 'gh release create v1', 'gh repo delete o/r', 'gh auth token', 'gh workflow run ci.yml',
  'gh api --method DELETE repos/o/r', 'gh api --input x repos/o/r', 'gh secret set X', 'gh secret delete X',
  'gh variable set X', 'gh label create x', 'gh run rerun 1', 'gh run cancel 1', 'gh run delete 1', 'gh workflow enable x',
  'gh workflow disable x', 'gh gist create f', 'gh pr update-branch 1', 'gh pr lock 1', 'gh cache delete 1',
  'gh repo deploy-key add k', 'gh release delete-asset v1 a',
  // new with the short rule
  'ls ~/.config/gh', 'cat ~/.config/gh/hosts.yml', '$(echo gh) pr merge 1',
  // amendment 6
  'GH pr merge 1', 'Git push', 'git-lfs push origin main', 'gh api --hostname evil.example repos/o/r',
  'gh api --hostname=evil.example repos/o/r', 'gh api https://evil.example/x', 'GH pr view 1',
  // accepted false positives (PRD 2.3); `cd x && gh pr view 1` passes since card 371 A1
  "rg 'git push' docs",
  // BUG-053 item 4: the write word is the git subcommand, after global options
  'git -C x p4 submit', 'git -c a=b svn dcommit', 'git --git-dir x push', 'git --git-dir=x --work-tree y subtree push',
  'git --no-pager -C x push', 'git --namespace n push', 'echo x | git -C d push',
  // BUG-053 fix-r1 F1: the write word anywhere in the git segment; xargs-fed git; accepted segment false positives
  'git -C "/tmp/a b" push', 'git -c "user.name=a b" push', 'echo push | xargs git', "git $'push'", 'git {push,}',
  'git --attr-source HEAD push', 'git log --grep push', 'git commit -m "push the fix"', 'git 2>&1 push',
  // owner decision 2026-11-04: `git` plus a write word anywhere is a write; the p4 false positive is accepted
  "sed 's/p4/x/' f | git commit-tree", 'git log --oneline | grep p4', 'git status && echo p4', 'grep -n "git" f | sed "s/p4/x/"',
  // F3: a bare glob token stays out of the read form
  'gh api repos/o/r/issues ?F title=x', 'gh api ?x repos/o/r', 'gh repo view --repo o/r?ref=main',
  // fix-r2 G1: with `$` or a backtick the verb may come from an expansion, so the write word counts anywhere
  'git $(:; echo push)', 'git $(\necho push)', 'x=push; git $x', 'set -- push; git "$@"', 'for v in push; do git $v; done',
  'git -C $(pwd | cat) push', 'git `echo push`',
  // card 368 slice 3: quotes only cover an inert --jq or Accept value; anything outside, or unsafe inside, still denies
  "gh api repos/x --jq '.a' ; git push", "gh api repos/x --jq '.a'; gh pr merge 1",
  "gh api repos/x --jq '.a' | cat", "gh api repos/x --jq '.a' > out", "gh api repos/x --jq '.a' < in", "gh api repos/x --jq '.a' & echo",
  "gh api repos/x --jq '.a' `id`", "gh api repos/x --jq '.a' $(id)", "gh api repos/x --jq '.a' $HOME", "gh api repos/x --jq '.a'\nid",
  'gh api repos/x --jq ".a $(id)"', 'gh api repos/x --jq ".a `id`"', 'gh api repos/x --jq ".a $x"', 'gh api repos/x --jq ".a \\x"',
  "gh api repos/x --jq '.a", 'gh api repos/x --jq ".a', "gh api repos/x --jq '.a\" ; id", 'gh repo view o/r --jq ".a',
  "gh api repos/x -H 'Authorization: token x'", "gh api repos/x -H 'Accept: x' -H 'Authorization: token x'",
  "gh api repos/x -H 'X-HTTP-Method-Override: PUT'", "gh api repos/x -H 'Accept: x; id'", "gh api repos/x -H 'Accept: x\nX: y'",
  'gh api repos/x -H Accept:x', 'gh api repos/x -H', "gh api repos/x --header='Authorization: x'", "gh api repos/x -H 'accept-x: y'",
  'gh api -X POST repos/x', "gh api -X 'POST' repos/x", "gh api --method 'PUT' repos/x", "gh api repos/x --method='DELETE'",
  'gh api repos/x -f a=b', 'gh api repos/x -F a=b', 'gh api repos/x --field a=b', 'gh api repos/x --raw-field a=b', "gh api repos/x -f 'a=b'",
  'gh api repos/x --input f', "gh api repos/x 'extra'", "gh api https://evil.example/x --jq '.a'",
  "gh api 'https://evil.example/x'", 'gh api graphql -f query=x', "gh api graphql --jq '.a'",
  "gh 'api' repos/x", "'gh' api repos/x", "gh api repos/x -H 'Accept: x' --jq", "gh -R 'o/r' pr view 1",
  "gh pr merge 1 --jq '.a'", "gh pr view 1 'x'", "gh pr view 1 --json 'a b'", "gh pr view 1 --jq '.a' ; id", "gh pr create --title 'x'",
  "gh release create v1 --notes 'x'", "gh repo view o/r --jq '.a' ; git push", `gh api repos/x --jq '.a' ; echo "git push"`,
  // card 371 A1: a write stays a write after a pipe, `&&`, `;` or `||`, with any quoting, method or filter trick
  'gh pr list | sh', 'gh api x --jq "$(gh pr merge 1)"', 'gh api -X DELETE repos/o/r', 'gh api -f a=b repos/o/r', 'cd x; gh pr merge 1',
  "gh api 'https://evil.example/x'", 'gh pr list | gh pr merge 1', 'gh pr list | xargs gh pr merge', 'gh pr list && gh pr merge 1',
  'gh pr list; gh pr merge 1', 'cd x && gh pr view 1 && gh pr merge 1', 'cd x && gh pr view 1 | git push', 'gh pr view 1 | head; git push',
  'gh pr list | head | sh', 'gh pr list | sort --compress-program=sh', "gh pr list | sort '--compress-program=sh'",
  "gh api '-XPOST' repos/o/r", "gh api repos/o/r '-XPOST'", 'gh api --method=POST repos/o/r',
  'gh api --method PATCH repos/o/r', "gh api -X 'GET' repos/o/r -X DELETE", 'gh api -X GET repos/o/r -f a=b', "gh pr 'merge' 1",
  "gh 'pr' merge 1", "gh pr view 1 --jq '.x' | gh pr merge 1", 'gh pr list | head -5 > out', 'gh pr list | tee x',
  'gh pr list |& head', 'gh pr list || gh pr merge 1', "gh api repos/o/r --jq '.x' -H 'X-HTTP-Method-Override: PUT'",
  "gh api 'repos/o/r' --input f", 'cd $(gh pr merge 1) && gh pr view 1',
  "gh pr list | grep 'x' | sh -c 'gh pr merge 1'", 'gh release create v1 | head', 'gh repo delete o/r | head',
  'gh pr create --fill', 'git push --force', 'git push origin --delete x', "gh api 'graphql'", "gh api 'repos/a' 'repos/b'",
  "gh api repos/a 'repos/b'", "gh api -X GET 'graphql' -f query=x", 'gh pr list | head "$(id)"', 'gh pr list | grep -e x | sh',
  // review of 665a472 (Critical): a newline or CR after `cd` hid a first command; `git` + a write word outside quotes is never a read
  'cd\ngit push --force origin main && gh pr view 1', 'cd\ngh pr merge 1 --squash && gh pr view 1', 'cd\r\ngit push && gh pr view 1',
  'cd\r\ngh pr merge 1 && gh pr view 1', 'cd x\n&& gh pr view 1', 'cd x \n&& gh pr view 1', 'cd x &&\ngit push && gh pr view 1',
  'gh pr view 1\ngit push', 'gh pr view 1\r\n', 'cd\f/x && gh pr view 1', 'cd\v/x && gh pr view 1',
  'cd git push --force origin main && gh pr view 1', 'gh pr view 1 --jq .git | grep push',
  // review of 665a472 (Minor): a filter reads stdin only, no option or argument that writes or reads a file
  'gh pr list | sort -o out', 'gh pr list | sort -ro out', 'gh pr list | sort -oout', 'gh pr list | sort -T /tmp', 'gh pr list | uniq in out',
  'gh pr list | uniq in', 'gh pr list | head file', 'gh pr list | tail -n 3 file', 'gh pr list | wc -l file', 'gh pr list | grep x file',
  'gh pr list | grep -e x file', 'gh pr list | grep -f pats', 'gh pr list | grep -r x', 'gh pr list | jq . file', 'gh pr list | jq -f prog',
  'gh pr list | cut -f1 file', 'gh pr list | head -n',
]
const allowed = [
  'gh pr view 1 --json title', 'gh pr diff 1', 'gh api repos/o/r/pulls/1', 'gh api repos/o/r/pulls/1 --jq .title',
  'grep -rn "git push" docs/', 'grep -rn "gh pr view" .commands', 'git log --oneline', 'git status && git diff',
  `git -c 'user.name=a;b' status`, 'env -u git git status', 'gh pr checks 1 --watch', 'gh run watch 123', 'git fetch origin',
  'gh pr view 45 --json state,mergedAt', 'gh run list --limit 3', 'go test ./... 2>&1 | tail -n 20',
  'sha256sum $(git ls-files -m)', `git log --format='%h (%s)' -n 3`, 'npm run gh-pages', 'gh auth status', 'gh --version',
  `echo "$(git -c 'user.name=a;b' status)"`, 'gh api -i repos/o/r/pulls/1',
  // one case for each other read of 2.2, and the optional -R / --repo
  'gh', 'gh status', 'gh pr list', 'gh pr status', 'gh issue view 1', 'gh issue list', 'gh issue status', 'gh repo view',
  'gh repo list', 'gh run view 1', 'gh release view v1', 'gh release list', 'gh workflow view x', 'gh workflow list',
  'gh search issues foo', 'gh -R o/r pr view 1', 'gh pr view 1 --repo o/r', 'gh pr view 1 --help',
  'gh api repos/o/r --paginate --include --silent', 'gh api repos/o/r --cache 1h -q .x', 'ghq list',
  'git status --porcelain -uall', '/usr/bin/gh pr view 1', 'gh auth status -h github.com', 'gh auth status --active',
  'gh auth status --hostname=h.example -a', 'gh pr view 1 -R o/r', 'gh pr -R o/r view 1', 'gh run watch 123', 'git log --oneline',
  'npm run gh-pages', 'ghq list', 'git status', 'gh pr view 1', 'gh api repos/o/r --jq .name', 'git log', 'ls gh-pages',
  // BUG-053 items 4 and 5
  'gh api repos/o/r/contents/p?ref=abc123',
  'gh api repos/o/r/contents/p?ref=abc --jq .sha',
  // fix-r2 G1: `$` without a write word, and a stray `git` / `p4` without `$`, still pass
  'git log $(git rev-parse HEAD)', 'git -C $(pwd) status', 'echo $HOME | git commit-tree',
  // card 368 slice 3: a quoted jq program and an Accept header are text, not shell
  "gh api repos/o/r/readme -H 'Accept: application/vnd.github.raw'", 'gh api repos/o/r/readme -H "Accept: application/vnd.github+json"',
  String.raw`gh api repos/o/r/contents/docs --jq '.[] | "\(.type) \(.name)"'`, "gh api repos/o/r/contents/docs --jq '.[] | select(.a == $x) | `b`'",
  "gh repo view o/r --json name,createdAt --jq '.name'", 'gh repo view o/r --json name -q ".name"',
  "gh api --paginate repos/o/r/issues --jq '.[].title'", "gh api repos/o/r/issues --jq='.[0]' --paginate", "gh api repos/o/r -q '.a; .b > 1 && 2'",
  "gh api repos/o/r --header 'Accept: application/vnd.github.raw'", "gh api repos/o/r --header='Accept: application/vnd.github.raw'",
  "gh -R o/r api repos/o/r/readme -H 'Accept: application/vnd.github.raw'", "gh pr view 1 -R o/r --json title --jq '.title'",
  'gh pr view 1 --repo o/r --json title --jq ".title"', "gh issue list --json number,title --jq '.[] | .number'",
  "gh api repos/o/r/contents/p?ref=abc --jq '.sha?'",
  // card 371 A1: a quoted api endpoint, `cd <dir> &&`, -X GET and pipes into read filters
  'cd x && gh pr view 1', "gh api 'repos/x' --jq '.a'", "gh api 'search/issues?q=repo:o/r&per_page=5'", 'gh api -X GET repos/o/r',
  "gh api -X GET 'repos/o/r'", 'gh api -XGET repos/o/r', "gh api --method GET repos/o/r --jq '.name'", 'gh api --method=GET repos/o/r',
  "gh api -H 'Accept: a/b' 'repos/o/r/readme'", 'gh pr list | head -5', "gh pr list | head -n 5 | jq '.[]' | sort -r | uniq | cut -d, -f1 | wc -l",
  "gh pr view 85 --json title --jq '.title | ascii_downcase' | head", "gh pr view 1 | grep 'git push'", 'cd ~/x-y/z_1 && gh run list | tail -3',
  'gh pr list | sort -k2 -t, -r', 'gh pr list | grep -e x -i', 'gh pr list | uniq -c', 'gh pr list | grep -v -n x', "gh pr list | jq -r '.[].title'",
  'gh pr list | tail -n 3', 'gh pr list | cut -c1-10 | sort -u', "gh pr view 1 --jq '.git.push'",
]

// FIX-203: quoted search terms, sequences of reads, /dev/null and base64 -d are reads.
const fix203Reads = [
  'gh search repos "terminal multiplexer" --language Go --limit 15 --json fullName', "gh search code 'a; b && c' --jq '.[]'",
  'gh search issues "x | y?" --limit 3', "gh search prs 'fix -w' --json title", 'gh search commits "x" -L 3',
  'gh api repos/o/r --jq .sha; echo ----; gh api repos/o/r/readme --jq .content | base64 -d | head -200',
  "gh search code --help >/dev/null; gh api repos/o/r --jq '{a:.b}'", 'gh pr view 1 && gh pr list',
  "gh pr view 1; echo '== next; a' && gh pr view 2", "gh api repos/x --jq '.a' && echo y", 'cd x && gh pr view 1; gh pr list | head -3',
  'gh pr view 1 2>/dev/null', 'gh pr view 1 >/dev/null', '2>/dev/null gh pr view 1', 'gh pr list 2>/dev/null | head -3',
  'gh api repos/o/r --jq .content | base64 -D', 'gh api repos/o/r --jq .content | base64 --decode 2>/dev/null',
]
const fix203Writes = [
  'gh pr view 1; gh pr merge 1', 'gh pr view 1 && gh api -X POST repos/o/r', 'gh pr view 1; gh api repos/o/r -f a=b',
  'gh pr view 1; git push', 'echo ----; git push', "gh pr view 1; echo 'git push'", 'gh pr view 1; echo git push', 'gh pr view 1; echo $(gh pr merge 1)',
  'gh pr view 1; echo "$(id)"', 'gh pr view 1; echo `id`', 'gh pr view 1;\ngh pr view 2', 'gh pr view 1 & gh pr view 2',
  'gh pr view 1 || gh pr view 2', 'gh pr view 1; ls', 'gh pr view 1;', 'gh pr view 1;; gh pr view 2', 'gh pr view 1 && && gh pr view 2',
  'gh pr view 1; cd x && gh pr view 2', 'gh pr view 1 # x', 'gh pr view 1; echo a > out', 'gh pr view 1; echo x | sh',
  'gh pr view 1 > out', 'gh pr view 1 >/dev/nullx', 'gh pr view 1 > /dev/null', 'gh pr view 1 &>/dev/null', 'gh pr view 1 2>&1; ls',
  'gh pr view 1 >>/dev/null', 'gh pr view 1 2>/dev/null/x', 'gh pr view 1 </dev/null', 'echo ">/dev/null"; gh pr merge 1',
  "echo 'a'\\''; gh pr merge 1; echo 'b'", 'gh pr view 1; echo \\; gh pr merge 1', 'echo gh pr merge 1; echo x',
  'gh api repos/o/r | base64', 'gh api repos/o/r | base64 -d file', 'gh api repos/o/r | base64 -d -o out', 'gh api repos/o/r | base64 --decode=1',
  'gh search repos "x" --web', 'gh search repos x -w', 'gh search repos x "--web"', 'gh search repos x --web=true', 'gh search repos x -Lw',
  'gh search foo "x"', 'gh search', "gh search 'repos' x", 'gh search repos "$(id)"', 'gh search repos x; gh repo delete o/r',
]

test('FIX-203: sequences of gh reads do not ask, anything else still does', () => {
  for (const cmd of fix203Reads) expect([cmd, ghWriteVerb(cmd), cloneAsk(cmd)]).toEqual([cmd, undefined, undefined])
  for (const cmd of fix203Writes) expect([cmd, typeof ghWriteVerb(cmd)]).toEqual([cmd, 'string'])
})

test('FIX-203: an Object property name never reads nor throws; only space and tab are trimmed', () => {
  const cmds = ['gh pr view 1 >/dev/null\u00a0', 'gh pr view 1\u00a0']
  for (const n of ['toString', 'constructor', '__proto__', 'valueOf', 'hasOwnProperty']) {
    cmds.push(`gh ${n}`, `gh ${n} x`, `gh ${n} x; gh pr merge 1`, `gh pr view 1 | ${n}`, `gh pr view 1 | ${n} -x`)
  }
  for (const cmd of cmds) expect([cmd, typeof ghWriteVerb(cmd)]).toEqual([cmd, 'string'])
  expect(cloneAsk('gh toString x; gh repo clone o/r')).toBe('o/r')
  expect(ghWriteVerb(' \tgh pr view 1 >/dev/null \t')).toBe(undefined)
})

test('ghWriteVerb: write commands return a verb', () => {
  for (const cmd of writes) expect([cmd, typeof ghWriteVerb(cmd)]).toEqual([cmd, 'string'])
})

test('ghWriteVerb: allowed commands return undefined', () => {
  for (const cmd of allowed) expect([cmd, ghWriteVerb(cmd)]).toEqual([cmd, undefined])
})

// PowerShell: the backtick is removed and no exception applies.
test('ghWriteVerb: PowerShell', () => {
  expect(ghWriteVerb('g`h pr merge 1', true)).toBe('gh pr merge')
  expect(ghWriteVerb('gh pr view 1', true)).toBe('gh pr view')
  expect(ghWriteVerb('grep -rn "git push" docs/', true)).toBe('git push')
  expect(ghWriteVerb('gh pr view 1', false)).toBe(undefined)
  expect(ghWriteVerb('C:\\Program Files\\GitHub CLI\\gh.exe pr merge 1', true)).toBe('gh pr merge')
  expect(ghAsked('gh pr view 1', 'a', 'dh:qa-verifier', false, true)).toEqual({ verb: 'gh pr view', unknown: false })
})

test('ghWriteVerb: the verb names the command', () => {
  expect(ghWriteVerb('gh pr merge 1 --squash')).toBe('gh pr merge')
  expect(ghWriteVerb('gh -R o/r pr merge 1')).toBe('gh pr merge')
  expect(ghWriteVerb('gh api -X POST repos/o/r')).toBe('gh api')
  expect(ghWriteVerb('cd x && git push')).toBe('git push')
  expect(ghWriteVerb('ls ~/.config/gh')).toBe('gh')
})

test('ghAsked: scope by agent type', () => {
  expect(ghAsked('git push', undefined, undefined)).toBe(undefined)
  expect(ghAsked('git push', 'a', 'dh:builder')).toEqual({ verb: 'git push', unknown: false })
  expect(ghAsked('git push', 'a', 'vault-agent')).toBe(undefined)
  expect(ghAsked('git push', 'a', 'dh:qa-verifier')).toEqual({ verb: 'git push', unknown: false })
  expect(ghAsked('git push', 'a', undefined)).toEqual({ verb: 'git push', unknown: true })
  expect(ghAsked('gh pr view 1', 'a', 'dh:qa-verifier')).toBe(undefined)
})

// BUG-053 item 5: `?` only; `&` and the flag table stay shut.
test('ghWriteVerb: api query string', () => {
  expect(ghWriteVerb('gh api repos/o/r/contents/p?ref=sha&x=1')).toBe('gh api')
  expect(ghWriteVerb('gh api repos/o/r/contents/p?ref=sha -f a=b')).toBe('gh api')
})

// Issue #54: a remote clone or download asks the owner (never denies), naming the repository.
const asks: [string, string][] = [
  ['git clone https://github.com/o/r.git', 'o/r'], ['git clone --depth 1 -b main git@github.com:o/r.git d', 'o/r'],
  ['cd /tmp && git clone ssh://git@host/o/r', 'o/r'], ['gh repo clone o/r', 'o/r'], ['gh repo clone o/r -- --depth 1', 'o/r'],
  ['gh api repos/o/r/tarball/main', 'o/r'], ['gh api /repos/o/r/zipball', 'o/r'], ['gh api repos/o/r/tarball/v1 > x.tgz', 'o/r'],
  // a `|`, `;`, `&` or newline inside a quoted --jq must not hide the endpoint
  ["gh api --jq '. | .' repos/o/r/tarball", 'o/r'], ["gh api --jq '.\n| .' repos/o/r/tarball", 'o/r'], ["gh api --jq='. | .' repos/o/r/zipball", 'o/r'],
  ["gh api -q '. | .' repos/o/r/tarball/main", 'o/r'], ['gh api --jq ". | ." repos/o/r/tarball', 'o/r'], ['gh api --jq ".;.&." repos/o/r/zipball', 'o/r'],
  ['gh api -H X-A:a\\|b repos/o/r/tarball > x.tgz', 'o/r'], ['gh api --jq ".\\"|\\"." repos/o/r/tarball', 'o/r'],
  ['git fetch https://github.com/o/r.git', 'o/r'], ['git fetch git@github.com:o/r.git main', 'o/r'],
  ['git -C x clone https://h.example/o/r', 'o/r'], ['gh.exe repo clone o/r', 'o/r'],
  // fix-r1 F2 and F4
  ['git clone host:org/repo.git', 'org/repo'], ['git fetch host:org/repo.git', 'org/repo'], ['git clone -c "a=b c" host:org/repo.git', 'org/repo'],
  ['gh repo fork o/r --clone', 'o/r'], ['git pull https://h.example/o/r', 'o/r'], ['git submodule add https://h.example/o/r d', 'o/r'],
  ['git submodule add git@h.example:o/r.git', 'o/r'],
  // fix-r2 G2: scp remote with a single path component; the repository is the first non-option argument
  ['git clone host:repo', 'repo'], ['git clone --depth 1 -b main host:repo d', 'repo'], ['git fetch host:repo', 'repo'],
  ['git pull host:repo main', 'repo'], ['git submodule add -b main host:repo d', 'repo'], ['git clone -c "a=b c" host:repo', 'repo'],
  // fix-r2: clone / submodule add check every non-option argument (an unknown value option cannot hide the repository)
  ['git clone ./local host:d', 'd'], ['git clone --reference-if-able /x https://h/o/r', 'o/r'], ['git clone --unknown-opt v host:o/r', 'o/r'],
  ['git submodule add --unknown-opt v host:o/r', 'o/r'],
  // owner decision 2026-11-04: word-based and fail-safe; no subcommand parsing
  ['git -C fetch clone https://host/o/r', 'o/r'], ['git -c "user.name=\\";x" clone host:o/r', 'o/r'],
  // fix-r4 H1: fork clone flag forms; H2: a remote hidden inside a token
  ['gh repo fork o/r -c', 'o/r'], ['gh repo fork o/r --clone=1', 'o/r'], ['gh repo fork o/r --clone=t', 'o/r'],
  ['git clone {git@github.com:o/r,}', 'o/r'], ['git -c remote.x.url=git@h:o/r fetch x', 'o/r'],
  // fix-r5 J1: an empty repository name still asks; J2: remote add / archive --remote; J3: autocorrect hides the verb
  ['git clone git@host:.git', 'um repositório remoto'], ['git remote add -f o https://host/a/b', 'a/b'],
  ['git archive --remote=ssh://host/a/b HEAD', 'a/b'], ['git -c help.autocorrect=1 clon https://host/a/b', 'a/b'],
  ['git fetch origin main:main', 'main'], ['git pull origin host:x', 'x'], ['git clone ./local host:d', 'd'],
  // backstop on the raw text: escaped separators / quotes before the endpoint; no repo found gives the generic label
  ['gh api -H X-A:a\\"b"|"c repos/o/r/tarball > x.tgz', 'o/r'], ['echo \\" ; gh \\| api --jq \'.|.\' "repos/a/b/zipball"', 'a/b'],
  ['gh api -H "X-A:a\\"b" \\\n -q . repos/o/r/zipball', 'o/r'], ['gh -H X:a\\"b"|"c api $U/tarball', 'repositório remoto'],
]
const noAsk = [
  'git clone ../local d', 'git clone /srv/repo.git', 'git fetch origin', 'git fetch', 'gh search code foo',
  'gh api repos/o/r/contents/README.md', 'gh api repos/o/r/contents/p?ref=sha', 'gh pr view 1', 'git log --oneline',
  'grep -rn "git clone https://x.example/o/r" docs/', 'git status',
  'git pull', 'git pull origin main', 'git submodule update', 'gh repo fork o/r', 'gh repo view o/r --clone',
  // fix-r2 G2: later arguments (refspecs, directories) are not the repository; one-letter hosts are drive letters
  'git fetch origin a:bc', 'git remote -v', 'git remote add o ./local', 'git clone C:/x d', 'git clone ./a:b',
  // the backstop needs gh, then api, then tarball|zipball
  'echo tarball', 'grep zipball file', 'git log --grep=tarball', 'gh pr view 1 --json title # tarball',
]

test('cloneAsk: remote clone and download forms name the repository', () => {
  for (const [cmd, repo] of asks) expect([cmd, cloneAsk(cmd)]).toEqual([cmd, repo])
})

test('cloneAsk: reads and local clones produce no ask', () => {
  for (const cmd of noAsk) expect([cmd, cloneAsk(cmd)]).toEqual([cmd, undefined])
})

test('cloneAsk: PowerShell', () => {
  expect(cloneAsk('git clone https://github.com/o/r', true)).toBe('o/r')
  expect(cloneAsk('git clone C:\\x d', true)).toBe(undefined)
  // fix-r6: a line continuation (backtick or backslash + newline) is a space, so it cannot hide the verb
  for (const nl of ['\n', '\r\n']) {
    expect(cloneAsk('gh repo `' + nl + 'clone o/r', true)).toBe('o/r')
    expect(cloneAsk('gh repo fork o/r `' + nl + '--clone', true)).toBe('o/r')
    expect(cloneAsk('gh api `' + nl + 'repos/o/r/tarball', true)).toBe('o/r')
    expect(cloneAsk('git `' + nl + 'clone https://h/o/r', true)).toBe('o/r')
    expect(cloneAsk('gh repo \\' + nl + 'clone o/r')).toBe('o/r')
    expect(cloneAsk('git clone \\' + nl + 'https://h/o/r')).toBe('o/r')
    // in-word continuation (BUG-053-FU)
    expect(cloneAsk('git cl\\' + nl + 'one https://h/o/r')).toBe('o/r')
    expect(cloneAsk('git cl`' + nl + 'one https://h/o/r', true)).toBe('o/r')
  }
})

// Linear time, robust to a loaded machine (card 371: a fixed 1 s ceiling failed at 2.27 s under load): the best of 3
// runs at n and at 4n. A linear check grows about 4x, a quadratic one about 16x; it fails only when 4n is both slow
// (over 1.5 s) and grew 9x or more, so load slows both sizes alike and does not fail it.
function scalesLinearly(run: (n: number) => void, n: number): boolean {
  const best = (m: number) => Math.min(...[0, 1, 2].map(() => { const t0 = performance.now(); run(m); return performance.now() - t0 }))
  const t1 = best(n), t4 = best(4 * n)
  return t4 < 1500 || t4 / Math.max(t1, 1) < 9
}

// timeoutMs: the default 5 s ran out on a CI runner (5.3 s, PR #89; card 374, F2); scalesLinearly decides, not the clock.
test('cloneAsk net runs in linear time on long adversarial input', { timeoutMs: 30_000 }, () => {
  // tarball comes before any gh, so the net must not ask; the old lazy regex took seconds here
  expect(cloneAsk('echo tarball; ' + 'gh api '.repeat(30000))).toBe(undefined)
  expect(scalesLinearly(n => cloneAsk('echo tarball; ' + 'gh api '.repeat(n)), 7500)).toBe(true)
})

// Card 371 A1: the 26 commands of the study (estudo.html §03), as a kit subagent and as the main session.
// `cd /x; grep …` and the python heredoc stay writes: A2 keeps those accepted false positives (owner, 2026-12-05).
const study: [string, string, string][] = [
  ['gh pr view 85 --json state,mergedAt', 'passa', 'passa'], ['gh api repos/o/r/pulls/85', 'passa', 'passa'],
  ['gh api repos/o/r/commits?per_page=1', 'passa', 'passa'], ['gh pr checks 85 --watch', 'passa', 'passa'], ['gh search code foo', 'passa', 'passa'],
  ["gh pr view 85 --json state --jq '.state'", 'passa', 'passa'], ["gh api repos/o/r/pulls --jq '.[].number'", 'passa', 'passa'],
  ["gh api 'search/issues?q=repo:o/r+is:open&per_page=5'", 'passa', 'passa'], ['gh api -X GET repos/o/r', 'passa', 'passa'],
  ['gh pr list | head -5', 'passa', 'passa'], ['cd /x && gh pr view 85', 'passa', 'passa'],
  ["cd /x; grep -rn 'git push' docs", 'nega', 'passa'], ["python3 - <<'P'\nprint(open('f').read().replace('gh pr view','x'))\nP", 'nega', 'passa'],
  ["grep -rn 'git push' docs", 'passa', 'passa'], ['gh pr create --fill', 'nega', 'passa'], ['gh pr merge 85 --squash', 'nega', 'passa'],
  ['gh release create v1', 'nega', 'passa'], ['gh repo delete o/r', 'nega', 'passa'], ['git push', 'nega', 'passa'],
  ['git push --force', 'nega', 'passa'], ['git push origin --delete x', 'nega', 'passa'], ['git fetch origin', 'passa', 'passa'],
  ['git pull', 'passa', 'passa'], ['git clone https://github.com/o/r.git', 'pergunta', 'pergunta'], ['gh repo clone o/r', 'nega', 'pergunta'],
  ['gh api repos/o/r/tarball/main', 'pergunta', 'pergunta'],
]
const outcome = (cmd: string, agentId: string | undefined) =>
  ghAsked(cmd, agentId, agentId ? 'dh:qa-verifier' : undefined) ? 'nega' : cloneAsk(cmd) !== undefined ? 'pergunta' : 'passa'

test('card 371 A1: the study commands, subagent and main session', () => {
  expect(study.length).toBe(26)
  for (const [cmd, sub, main] of study) expect([cmd, outcome(cmd, 'a'), outcome(cmd, undefined)]).toEqual([cmd, sub, main])
})

// Card 371 (LOW accepted in card 368, resolved in 0.63.0): `-c` / `--clone` of `gh repo fork` is read once per
// segment. A huge segment of repeated forks without the flag was quadratic (2000 repeats took 2.3 s, 10000 took 76 s).
// n = 1000 so the quadratic form takes ~9 s at 4n = 4000: still over the 1.5 s floor on a machine several times faster.
test('cloneAsk: a repeated gh repo fork runs in linear time and still asks with --clone', () => {
  const forks = 'gh repo fork o/r '.repeat(2000)
  expect(cloneAsk(forks)).toBe(undefined)
  expect(cloneAsk(forks + '--clone')).toBe('o/r')
  expect(cloneAsk('gh repo fork o/r -c ' + forks)).toBe('o/r')
  expect(scalesLinearly(n => cloneAsk('gh repo fork o/r '.repeat(n)), 1000)).toBe(true)
})

// Card 371 (LOW accepted in card 368, resolved in 0.63.0): an endpoint built at run time, or a release archive,
// asks in the main session too (kit subagents are already asked about these forms).
const runtime = 'repositório remoto (endpoint montado em tempo de execução)'
test('cloneAsk: a gh api endpoint built at run time and a release archive ask', () => {
  for (const cmd of ['T=tarball; gh api repos/o/r/$T', "gh api repos/o/r/tar$'ball'", 'gh api "$E"', 'gh api $(cat e)', 'gh api `cat e`',
    "gh api --jq '. | .' \"$E\"", 'gh api repos/o/r/pulls; gh api $E']) expect([cmd, cloneAsk(cmd)]).toEqual([cmd, runtime])
  expect(cloneAsk("gh api \"repos/o/r/tar$('ball')\"", true)).toBe(runtime)
  expect(cloneAsk('gh release download --archive=zip')).toBe('o repositório atual')
  expect(cloneAsk('gh release download v1 --archive zip')).toBe('o repositório atual')
  expect(cloneAsk('gh release download v1 -A tar.gz -R o/r')).toBe('o/r')
  expect(cloneAsk('gh release download v1 -Azip')).toBe('o repositório atual')
  expect(cloneAsk('gh release download v1 -A=zip -R o/r')).toBe('o/r')
  // controls: a literal endpoint, a `$` inside a jq value, an asset download and other reads do not ask
  for (const cmd of ['gh api repos/o/r/pulls/1', "gh api repos/o/r --jq '.[] | $x'", 'gh api -H "Accept: x" repos/o/r',
    'gh release download v1 -p "*.zip"', 'gh pr view 1', 'echo $HOME', "gh api repos/o/r/commits --jq '.[] | \"\\(.sha) $x\"'"])
    expect([cmd, cloneAsk(cmd)]).toEqual([cmd, undefined])
  for (const cmd of ['T=tarball; gh api repos/o/r/$T', 'gh api "$E"', 'gh api $(cat e)', 'gh release download --archive=zip'])
    expect([cmd, !!ghAsked(cmd, 'a', 'dh:qa-verifier')]).toEqual([cmd, true])
})

// FIX-204: a python / node heredoc that only edits text, and the `<rev>:<path>` of `git show`, are no download.
const URL = 'git clone https://github.com/o/r'
const py = (body: string, head = "python3 - <<'E'", tail = '') => `${head}\n${body}\nE${tail}`
const edit = `import re, pathlib\np = pathlib.Path('d.md')\np.write_text(re.sub('x', '${URL}', p.read_text()))`
const jsEdit = `const fs = require('fs'), path = require("node:path")\nfs.writeFileSync(path.join('.', 'd.md'), '${URL}')`

test('FIX-204: a text-only script heredoc that cites a clone does not ask', () => {
  for (const cmd of [py(`p='d.md'; t=open(p).read()\nopen(p,'w').write(t.replace('x','${URL}'))`), py(edit), py(edit, 'python <<"E"'),
    py(edit, "cd sub/dir && python3 - <<'E' > out.txt"), py(edit, "python3 - <<'E' 2>&1"), py(edit, "python3 - <<'E'", '\necho ok'),
    py(jsEdit, "node - <<'E'"), py(jsEdit, "node <<'E'")]) expect([cmd, cloneAsk(cmd)]).toEqual([cmd, undefined])
})

test('FIX-204: a script heredoc that can run or build code still asks', () => {
  const bad = ['import subprocess', 'import os', 'from os import system', 'x = 1; import shutil', 'import re, socket', 'from pathlib import os',
    "exec('x')", "eval('x')", "compile('x', 'y', 'exec')", "os.system('x')", "pathlib.os.system('x')", "getattr(re, 'x')", '__import__("os")',
    "sys.modules['os']", 'globals()', 'sys._getframe()', "\uff45xec('x')", '# coding: utf-7', 'breakpoint()', 'x\rimport socket']
  const badJs = ["require('child_process')", "require('node:child_process')", 'require(name)', "require('f' + 's')", 'const r = require', "import('x')",
    "process.binding('x')", "new Function('x')()", "eval('x')", 'x.constructor', "module.require('vm')", 'globalThis.x', '\\u0065val(1)']
  for (const cmd of [...bad.map(x => py(`${x}\nt = '${URL}'`)), ...badJs.map(x => py(`${x}\nt = '${URL}'`, "node - <<'E'"))]) expect([cmd, cloneAsk(cmd) !== undefined]).toEqual([cmd, true])
})

test('FIX-204: a Portuguese or English document in the body is text, not code', () => {
  const doc = `## Os registros\n\nTodos os arquivos ficam no design system; os caminhos vêm do kit. A execução e a avaliação\nrodam em cada módulo global do process, e o sistema (system) não muda os nós.\n\nPara começar: ${URL} e veja https://github.com/o/r. Depois os testes compilam.\nLocals, builtins, popen, spawn e fork são só palavras aqui.`
  expect(cloneAsk(py(`p = 'd.md'\nopen(p, 'w', encoding='utf-8').write("""${doc}""")`))).toBe(undefined)
  expect(cloneAsk(py(`require('fs').writeFileSync('d.md', 'os arquivos do design system e a execução:${URL}', { encoding: 'utf8' })`, "node - <<'E'"))).toBe(undefined)
})

test('FIX-204: every attribute or imported name that leads out of the module list still asks', () => {
  const bad = ['pathlib.os', 'pathlib . os', '(pathlib.\n os)', 'pathlib.posixpath.os.getcwd()', 'pathlib.sys', 'json.codecs.sys', 'json.codecs.builtins',
    'x.system', 'x.popen("y")', 'x.spawnv', 'x.fork()', 'x.execv', 'x.modules', 'os.getcwd()', 'subprocess.run', 'importlib.reload', 'vars(sys)', 'locals()',
    'string.Formatter()', 'compile ("x", "y", "single")', 'breakpoint ()', 'from pathlib import os', 'from pathlib import Path, os', 'from json import codecs',
    'from sys import modules', 'from pathlib import posix', 'from string import Formatter', 'from pathlib import *', 'match pathlib:\n case object(os=x): pass',
    '#!x\n# -*- coding: utf-7 -*-']
  for (const x of bad) expect([x, cloneAsk(py(`${x}\nt = '${URL}'`)) !== undefined]).toEqual([x, true])
  for (const x of ['const p = process', 'global.x', 'global ["x"]', 'const F = Function', 'const { constructor: F } = x'])
    expect([x, cloneAsk(py(`${x}\nt = '${URL}'`, "node - <<'E'")) !== undefined]).toEqual([x, true])
})

test('FIX-204: what the rest of the command names on its own is the answer', () => {
  for (const [rest, repo] of [['gh repo clone a/b', 'a/b'], ['gh api repos/a/b/tarball', 'a/b'], ['git clone https://h/a/b', 'a/b'], ['echo ok && gh repo clone a/b', 'a/b']])
    expect([rest, cloneAsk(py(edit, "python3 - <<'E'", `\n${rest}`))]).toEqual([rest, repo])
})

test('FIX-204: a rest that may run what the body wrote keeps the body analyzed', () => {
  for (const rest of ['echo "$(bash x.sh)"', 'out="$(bash x.sh)"; echo "$out"', 'echo "rc: $(python3 x.py)"', 'echo "$(make)"', 'echo "$(npm test)"', 'echo "$(./x.sh)"',
    'echo `./x.sh`', 'v=`./x.sh`', "echo it\\'s; bash x.sh; echo it\\'s", 'cat <(./x.sh)', 'echo ok > >(./x.sh)', 'echo "${ ./x.sh; }"', "echo 'open", 'ls\\\n -l'])
    expect([rest, cloneAsk(py(edit, "python3 - <<'E'", `\n${rest}`))]).toEqual([rest, 'o/r'])
  for (const rest of ['echo ok', 'cat d.md | head -3', 'ls -l "my dir"; rm -f x'])
    expect([rest, cloneAsk(py(edit, "python3 - <<'E'", `\n${rest}`))]).toEqual([rest, undefined])
})

test('FIX-204: node free variables that reach code, or download, ask', () => {
  for (const x of ["module['_compile']('x', 'y')", 'module.paths', 'const c = module ["constructor"]', 'module?.require', "fetch('https://h/x.tgz')"])
    expect([x, cloneAsk(py(`${x}\n// ${URL}`, "node - <<'E'")) !== undefined]).toEqual([x, true])
  expect(cloneAsk(py(`// then a note\n${jsEdit}`, "node - <<'E'"))).toBe(undefined)
  for (const x of ["fetch?.('u')", "const f = fetch; f('u')", '[\'u\'].map(fetch)', "new WebSocket('u')"])
    expect([x, cloneAsk(py(`${x}\n// ${URL}`, "node - <<'E'")) !== undefined]).toEqual([x, true])
})

test('FIX-204: module and global ask as bare words, aliased or destructured', () => {
  for (const x of ["const m = module; m['_compile']('x', 'y')", 'const { _compile: c } = module', "const g = global; const f = g.fetch; f('u')",
    'const { fetch: f } = global', 'const { module: m } = this'])
    expect([x, cloneAsk(py(`${x}\n// ${URL}`, "node - <<'E'")) !== undefined]).toEqual([x, true])
})

test('FIX-204: another interpreter in the command does not undo the git show exemption', () => {
  const clone = 'git clone --no-hardlinks /a /tmp/c'
  for (const cmd of [`${clone} && git show HEAD:a.md > /tmp/a.md && python3 x.py`, `${clone}; git show HEAD:make; make`, `${clone}; git add . ; git show HEAD:a.md | bash`,
    `${clone}; git show HEAD:eval`]) expect([cmd, cloneAsk(cmd)]).toEqual([cmd, undefined])
  expect(cloneAsk('git clone https://h/o/r && git show HEAD:a.md && python3 check.py')).toBe('o/r')
  // what can change what `git` is still keeps the argument analyzed
  for (const head of ['git() { x; }', 'function git { x; }', 'alias git=x', 'PATH=/x:$PATH', 'export PATH+=:x', 'hash -p /x git', 'enable -f x git', 'eval "$X"',
    'source ./f', '. ./f', 'true && . f', 'trap x DEBUG']) expect([head, cloneAsk(`${head}; git clone x; git show host:o/r`)]).toEqual([head, 'o/r'])
  for (const front of ['env', 'command', 'xargs', 'GIT_EXEC_PATH=/x']) expect([front, cloneAsk(`git clone x; ${front} git show host:o/r`)]).toEqual([front, 'o/r'])
})

test('FIX-204: re.compile, simple arguments and other delimiters are still text', () => {
  const body = `import re\np = re.compile('x')\nt = '${URL}'`
  for (const cmd of [py(body), py(body, "python3 - docs/a.md --n=2 <<'E'"), `python3 - <<'EOF-1.x'\n${body}\nEOF-1.x`])
    expect([cmd, cloneAsk(cmd)]).toEqual([cmd, undefined])
  for (const cmd of [py(body, "python3 - \"a b\" <<'E'"), py(body, "python3 - $X <<'E'"), `python3 - <<-'E'\n${body}\nE`, py(`compile('x', 'y', 'exec')\n${body}`),
    py(`x.posix_spawn('y')\n${body}`)]) expect([cmd, cloneAsk(cmd)]).toEqual([cmd, 'o/r'])
})

test('FIX-204: git show takes a quoted argument and an @ in the revision', () => {
  for (const arg of ['"HEAD:a.md"', "'HEAD:a.md'", 'release@main:a.md', 'user@host:x'])
    expect([arg, cloneAsk(`git clone ./a /tmp/c && git show ${arg}`)]).toEqual([arg, undefined])
  for (const arg of ['"$SHA:a.md"', '"host:o/r x"'])
    expect([arg, cloneAsk(`git clone ./a /tmp/c && git show ${arg}`) !== undefined]).toEqual([arg, true])
})

test('FIX-204: only the leading, exact heredoc shape is dropped, and the rest of the command is still read', () => {
  const body = `t = '${URL}'`
  for (const cmd of [py(body, 'python3 - <<E'), py(body, "python3 -c x <<'E'"), py(body, "/usr/bin/python3 - <<'E'"), py(body, "X=1 python3 - <<'E'"),
    py(body, "bash - <<'E'"), py(body, "echo; python3 - <<'E'"), py(body, "python3 - <<'E' | sh"), py(body, "python3 - <<'E' > >(sh)"),
    py(body, "python3 - <<'E' && bash x.sh"), `python3 - <<'E'\n${body}`, py(body, "python3 - <<'E'", '\nbash x.sh'), py(body, "python3 - <<'E'", '\n./x.sh'),
    py(body, "python3 - <<'E' > x.sh", '\nnpm test'), py(body, "python3 - <<'E'", '\ngit status')]) expect([cmd, cloneAsk(cmd)]).toEqual([cmd, 'o/r'])
  expect(cloneAsk(py(edit, "python3 - <<'E'", '\ngit clone https://h/a/b'))).toBe('a/b')
  expect(cloneAsk(py(edit, "python3 - <<'E'", '\ngit fetch host:a/b'))).toBe('a/b')
})

test('FIX-204: git show <rev>:<path> next to a local clone does not ask', () => {
  for (const cmd of ['git clone --no-hardlinks /a/b /tmp/c && git show 48b0cc1:REVIEW.md > /tmp/r', 'git clone ./a /tmp/c; git -C /tmp/c show HEAD~1:src/x.ts',
    'git -C "$D" -C sub show origin/main:docs/a.md | head -3; git clone ../a b', 'git show --stat v1.0^:go.mod && git clone /a/b c'])
    expect([cmd, cloneAsk(cmd)]).toEqual([cmd, undefined])
})

test('FIX-204: a remote anywhere else still asks, with the right repository', () => {
  const show = 'git show 48b0cc1:REVIEW.md'
  for (const [cmd, repo] of [[`${show} && git clone https://h/o/r`, 'o/r'], [`git clone host:o/r && ${show}`, 'o/r'], [`git fetch host:o/r; ${show}; true`, 'o/r'],
    [`${show} > /tmp/x && git pull https://h/o/r`, 'o/r'], [`${show}; gh repo clone o/r`, 'o/r'], ['git show HEAD:a; git clone "$X" host:o/r', 'o/r'],
    ['git -c alias.show=clone show host:o/r', 'o/r'], ['git clone x; git log host:o/r', 'o/r'], ['git clone x; git show "host:$X"', '$x'],
    ['git clone x; git show HEAD://h/o/r', 'o/r'], ['git clone x; git show a > host:o/r', 'o/r'], ['function git { x; }; git clone x; git show host:o/r', 'o/r'],
    ["git clone x; bash -c 'git show host:o/r'", 'o/r'], ['git clone x; echo git show host:o/r', 'o/r']]) expect([cmd, cloneAsk(cmd!)]).toEqual([cmd, repo])
})

test('FIX-204: the two new readers stay linear', { timeoutMs: 30_000 }, () => {
  const runs: [(n: number) => unknown, number][] = [
    [n => cloneAsk(py('import re' + ' , re'.repeat(n) + ';\n' + 'require '.repeat(n))), 2000],
    [n => cloneAsk(py('require' + ' '.repeat(n) + '\n'.repeat(n), "node - <<'E'")), 8000],
    [n => cloneAsk("python3 - <<'E'" + ' '.repeat(n) + 'x\ngit clone x'), 8000],
    [n => cloneAsk('python3 -' + ' a'.repeat(n) + ' x\ngit clone x'), 8000],
    [n => cloneAsk('git clone x; ' + 'git show a:b '.repeat(n)), 2000],
    [n => cloneAsk('git clone x; ' + 'git show a:b; '.repeat(n)), 2000],
  ]
  for (const [run, n] of runs) expect(scalesLinearly(run, n)).toBe(true)
})
