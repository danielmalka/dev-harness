import { expect, test } from 'claude-code/testing'
import { cloneAsk, ghDenied, ghWriteVerb } from './gh-guard.ts'

// PRD-027 R2. Denied: any string verb.
const denied = [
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
  // owner decision 2026-11-04: `git` plus a write word anywhere is denied; the p4 false positive is accepted
  "sed 's/p4/x/' f | git commit-tree", 'git log --oneline | grep p4', 'git status && echo p4', 'grep -n "git" f | sed "s/p4/x/"',
  // F3: a bare glob token stays out of the read form
  'gh api repos/o/r/issues ?F title=x', 'gh api ?x repos/o/r', 'gh repo view --repo o/r?ref=main',
  // fix-r2 G1: with `$` or a backtick the verb may come from an expansion, so the write word counts anywhere
  'git $(:; echo push)', 'git $(\necho push)', 'x=push; git $x', 'set -- push; git "$@"', 'for v in push; do git $v; done',
  'git -C $(pwd | cat) push', 'git `echo push`',
  // card 368 slice 3: quotes only cover an inert --jq or Accept value; anything outside, or unsafe inside, still denies
  "gh api repos/x --jq '.a' ; git push", "gh api repos/x --jq '.a'; gh pr merge 1", "gh api repos/x --jq '.a' && echo y",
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
  // card 371 A1: a write stays denied after a pipe, `&&`, `;` or `||`, with any quoting, method or filter trick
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

test('ghWriteVerb: denied commands return a verb', () => {
  for (const cmd of denied) expect([cmd, typeof ghWriteVerb(cmd)]).toEqual([cmd, 'string'])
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
  expect(ghDenied('gh pr view 1', 'a', 'dh:qa-verifier', false, true)).toEqual({ verb: 'gh pr view', unknown: false })
})

test('ghWriteVerb: the verb names the command', () => {
  expect(ghWriteVerb('gh pr merge 1 --squash')).toBe('gh pr merge')
  expect(ghWriteVerb('gh -R o/r pr merge 1')).toBe('gh pr merge')
  expect(ghWriteVerb('gh api -X POST repos/o/r')).toBe('gh api')
  expect(ghWriteVerb('cd x && git push')).toBe('git push')
  expect(ghWriteVerb('ls ~/.config/gh')).toBe('gh')
})

test('ghDenied: scope by agent type', () => {
  expect(ghDenied('git push', undefined, undefined)).toBe(undefined)
  expect(ghDenied('git push', 'a', 'dh:release-manager')).toBe(undefined)
  expect(ghDenied('git push', 'a', 'vault-agent')).toBe(undefined)
  expect(ghDenied('git push', 'a', 'dh:qa-verifier')).toEqual({ verb: 'git push', unknown: false })
  expect(ghDenied('git push', 'a', undefined)).toEqual({ verb: 'git push', unknown: true })
  expect(ghDenied('gh pr view 1', 'a', 'dh:qa-verifier')).toBe(undefined)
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
// `cd /x; grep …` and the python heredoc stay denied: A2 keeps those accepted false positives (owner, 2026-12-05).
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
  ghDenied(cmd, agentId, agentId ? 'dh:qa-verifier' : undefined) ? 'nega' : cloneAsk(cmd) !== undefined ? 'pergunta' : 'passa'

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
// asks in the main session too (kit subagents are already denied these forms).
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
    expect([cmd, !!ghDenied(cmd, 'a', 'dh:qa-verifier')]).toEqual([cmd, true])
})

// CLONE-ASK: text is not a download. A heredoc body for a non-interpreter and the quoted arguments of commands that
// only print or store text never ask; the rest of the command, and every real clone, still does.
const TXT = "`git commit -m \"x\" && git clone <url>`, `echo x; gh repo clone o/r`, `dh memory write ... ; git fetch <url>`, Pendências: x"
const ownerCase = (recv: string) =>
  `mkdir -p $T && ${recv} > $T/criterio.md <<'EOF'\n${TXT}\nEOF\ncat > $T/TASK.md <<'EOF'\ngit pull host:o/r\nEOF\nprintf '%s' "${TXT.replace(/`/g, '').replace(/"/g, "'")}" | dh triagem antes --pedido-stdin 2>&1 | head -n 30`

test('cloneAsk: text-only heredocs and quoted arguments do not ask', () => {
  expect(cloneAsk(ownerCase('cat'))).toBe(undefined)
  for (const cmd of [
    `cat <<-'EOF'\n\t${TXT.replace(/`/g, '')}\n\tEOF`,`cat <<"EOF"\n${TXT}\nEOF`, `tee f <<'EOF'\n${TXT}\nEOF`,
    `dh memory write --kind note <<'EOF'\n${TXT}\nEOF`, `git commit -F - <<'EOF'\n${TXT}\nEOF`, `cat <<'EOF' | dh triagem antes\n${TXT}\nEOF`,
    `git commit -m "fix: git fetch https://h/o/r then git pull host:o/r"`, `git commit -am 'git clone https://h/o/r'`,
    `gh pr create --title "git clone host:o/r" --body "gh repo clone o/r"`, `gh pr comment 1 -b "git fetch https://h/o/r"`,
    `gh issue create -t "x" -b "gh api repos/o/r/tarball"`, `echo "git clone https://h/o/r"`, `printf '%s\\n' 'gh repo clone o/r'`,
    `dh memory write "git fetch https://h/o/r" 'Pendências: x'`, `echo "git pull host:o/r" 2>&1 | tee log`, `echo "git clone https://h/o/r" > f`,
  ]) expect([cmd, cloneAsk(cmd)]).toEqual([cmd, undefined])
})

test('cloneAsk: a heredoc for an interpreter, expansion, or a real command still asks', () => {
  const body = 'git clone https://github.com/o/r'
  for (const cmd of [
    ownerCase('bash'), `bash <<'EOF'\n${TXT}\nEOF`, `sh <<EOF\n${body}\nEOF`, `python3 - <<'P'\nimport os; os.system("${body}")\nP`,
    `ssh host <<EOF\n${body}\nEOF`, `env bash <<EOF\n${body}\nEOF`, `cat <<'EOF' | bash\n${body}\nEOF`, `cat <<'EOF' | sh -s\n${body}\nEOF`,
    `cat <<EOF\n$(${body})\nEOF`, `cat <<EOF\n\`${body}\`\nEOF`, `cat <<'EOF'\nx\nEOF\n${body}`, `cat <<'EOF'; ${body}\nx\nEOF`,
    `cat <<'EOF'\n${body}`, // no terminator: the text stays
    `echo "x <<EOF"\n${body}\nEOF`, `echo $(cat <<'EOF'\n${body}\nEOF\n)`, `(cat) <<'EOF'\n${body}\nEOF`,
  ]) expect([cmd, cloneAsk(cmd) !== undefined]).toEqual([cmd, true])
})

test('cloneAsk: the text commands hide only their own text', () => {
  const real = 'https://github.com/o/r'
  for (const cmd of [
    `git commit -m "x" && git clone ${real}`, `echo x; gh repo clone o/r`, `dh memory write "t" ; git fetch ${real}`,
    `printf '%s' "t" | dh triagem antes --pedido-stdin 2>&1 | head -n 30; git clone ${real}`, `echo "x" && git submodule add ${real}`,
    `git commit -m "x" | git clone ${real}`, `gh pr create --body "x" && gh api repos/o/r/tarball`,
    // the text goes into an interpreter, or the value is not inert: analyzed as before
    `echo "git clone ${real}" | bash`, `echo "git clone ${real}" 2>&1 | sh`, `printf '%s' "git clone ${real}" |& xargs -I{} sh -c {}`,
    `echo "git clone ${real}" | dh x | bash`, `echo "$(git clone ${real})"`, `echo "git clone ${real}" $(true)`,
    `git commit -m "$(git clone ${real})"`, 'git commit -m "a" -m `git clone ' + real + '`', `git commit -m git clone ${real}`,
    `echo git clone ${real}`, `echo "git clone ${real}`, `echo \\"; git clone ${real}`, `echo 'a'"b" git clone ${real}`,
    `gh pr create --body-file - && git clone ${real}`, `git -c core.x=y commit -m "x"; git clone ${real}`,
  ]) expect([cmd, cloneAsk(cmd) !== undefined]).toEqual([cmd, true])
})

// CLONE-ASK review round 1 (doubt review of 3bacd21). Every command below asks, or (second list) is text and does not.
const BODY = 'git clone https://github.com/o/r'
test('cloneAsk: a comment, a shadowed command or a non-text receiver keeps the heredoc body analyzed', () => {
  for (const cmd of [
    // finding 1: `#` starts a comment, so that `<<true` is no heredoc and the next line runs
    `git status # <<true\n${BODY}\ntrue`, `cat <<'EOF' # note\n${BODY}\nEOF`, `echo ok;# <<EOF\n${BODY}\nEOF`, `(# <<EOF\n${BODY}\nEOF`,
    `echo "${BODY}" # c`, `git commit -m "${BODY}" # c`, `true\n# <<'EOF'\n${BODY}\nEOF`,
    // finding 2: git / gh run aliases and extensions, a function or alias shadows cat, an assignment or a chain changes the receiver
    `git -c alias.y='!bash' y <<'EOF'\n${BODY}\nEOF`, `git status <<'EOF'\n${BODY}\nEOF`, `git -c user.name=x commit <<'EOF'\n${BODY}\nEOF`,
    `gh api x --input - <<'EOF'\n${BODY}\nEOF`, `gh pr view 1 <<'EOF'\n${BODY}\nEOF`,
    `cat(){ bash; }; cat <<'EOF'\n${BODY}\nEOF`, `cat(){ bash; }\ncat <<'EOF'\n${BODY}\nEOF`, `function cat { bash; }\ncat <<'EOF'\n${BODY}\nEOF`,
    `alias cat=bash\ncat <<'EOF'\n${BODY}\nEOF`, `eval "alias cat=bash"\ncat <<'EOF'\n${BODY}\nEOF`, `source ./f\ncat <<'EOF'\n${BODY}\nEOF`,
    `. ./f\ncat <<'EOF'\n${BODY}\nEOF`, `X=$Y cat <<'EOF'\n${BODY}\nEOF`, `PATH=/x cat <<'EOF'\n${BODY}\nEOF`, `export PATH=/x\ncat <<'EOF'\n${BODY}\nEOF`,
    `{ cat <<'EOF'\n${BODY}\nEOF\n}`, `echo hi | bash <<'EOF'\n${BODY}\nEOF`, `cat | bash <<'EOF'\n${BODY}\nEOF`, `cat <<'EOF' | git status\n${BODY}\nEOF`,
    `bash \\\ncat <<'EOF'\n${BODY}\nEOF`, `cat <<'EOF' > $(x)\n${BODY}\nEOF`,
    `echo(){ eval "$@"; }; echo "${BODY}"`, `echo "${BODY}" | git status`, `echo "${BODY}" | gh pr view 1`,
    // finding 3, the parts that stay strict: `git -c` before commit, an unquoted text argument
    `git -c core.hooksPath=x commit -m "${BODY}"`, `echo ${BODY}`, `dh memory write ${BODY}`,
  ]) expect([cmd, cloneAsk(cmd) !== undefined]).toEqual([cmd, true])
})

test('cloneAsk: git commit|tag and gh pr|issue receivers, quoted redirections and glued values are text', () => {
  for (const cmd of [
    `git tag -a v1 -F - <<'EOF'\n${BODY}\nEOF`, `gh pr create --body-file - <<'EOF'\n${BODY}\nEOF`, `gh issue comment 1 -F - <<'EOF'\n${BODY}\nEOF`,
    `true && cat <<'EOF'\n${BODY}\nEOF`, `cd x; cat <<'EOF'\n${BODY}\nEOF`, `cat <<'EOF' | tee f | head -n 3\n${BODY}\nEOF`,
    `cat <<'EOF' > "\${T}/x"\n${BODY}\nEOF`, `cat <<'EOF' >> $T/x\n${BODY}\nEOF`, `cat > "$HOME/a b" <<'EOF'\n${BODY}\nEOF`, `cat <<'EOF' >'x y' 2>&1\n${BODY}\nEOF`,
    `git commit --message="${BODY}"`, `git commit -m"${BODY}"`, `git commit --message='${BODY}'`, `gh pr create --title="${BODY}" --body="${BODY}"`,
    `echo "x" # plain words with a hash#inside`.replace('# plain words with a hash#inside', 'a#b'),
  ]) expect([cmd, cloneAsk(cmd)]).toEqual([cmd, undefined])
})

// CLONE-ASK code review round 1 (f708b5f): only a quoted delimiter is a heredoc, any interpreter word turns the
// removal off, and the usual `-m "$(cat <<'EOF' ... EOF\n)"` message is text.
test('cloneAsk: arithmetic `<<`, an expanding unquoted body, indirect execution and a strict message heredoc', () => {
  for (const cmd of [
    `cat $[1<<2]\n${BODY}\n2`, `cat <<EOF\n$\\\n(${BODY})\nEOF`, `cat <<EOF\n${BODY}\nEOF`, // 1, 2
    `printf -v x '${BODY}'; bash -c "$x"`, `printf -v x '${BODY}'\neval "$x"`, // 3
    `hash -p /bin/sh cat; cat <<'EOF'\n${BODY}\nEOF`, `enable -f x y; cat <<'EOF'\n${BODY}\nEOF`, `trap 'x' EXIT; echo "${BODY}"`, `read x; echo "${BODY}"`, // 4
    `git commit -m "$(cat <<EOF\nx\nEOF\n)" && ${BODY}`, `git commit -m "$(cat <<'EOF'\nx\nEOF\n)" && ${BODY}`, `git commit -m "$(bash <<'EOF'\n${BODY}\nEOF\n)"`,
    `git commit -m "$(cat <<'EOF'\nx\nEOF\n; ${BODY})"`, `git commit -m "$(cat <<'EOF'\nEOF\n${BODY}\nEOF\n)"`, `echo -m "$(cat <<'EOF'\n${BODY}\nEOF\n)"`,
    `git commit -m "$(cat <<'EOF'\n${BODY}`, `git commit -m "$(cat <<'EOF'\n${BODY}\nEOF\n)"; bash x.sh`, // 5, kept strict
    `git commit -m "\${X:-y} ${BODY}"`, `git commit -m "$((1)) ${BODY}"`, `git commit -m "$(${BODY})"`, // 6, kept strict
  ]) expect([cmd, cloneAsk(cmd) !== undefined]).toEqual([cmd, true])
  for (const cmd of [ // 5
    `git commit -m "$(cat <<'EOF'\nfix: ${BODY} and git pull host:o/r\n\nbody with "quotes" and 'apostrophes'\nEOF\n)"`,
    `git add . && git commit -m "$(cat <<"EOF"\n${BODY}\nEOF\n)"`, `git commit -a --message "$(cat <<-'EOF'\n\t${BODY}\n\tEOF\n)"`,
    `gh pr create --title "t" --body "$(cat <<'EOF'\n## Summary\n${BODY}\nEOF\n)"`, `gh issue comment 1 -b "$(cat <<'EOF'\n${BODY}\nEOF\n)"`,
    // 6: a plain variable and the escapes inside a double-quoted value
    'git commit -m "fix $VAR and ${HOME} \\"q\\" \\\\ \\$x git clone host:o/r"', 'gh pr create --body "$BRANCH ok git fetch https://h/o/r"',
    'echo "$X git pull host:o/r"', 'git commit --message="$X ${Y} git clone host:o/r"',
  ]) expect([cmd, cloneAsk(cmd)]).toEqual([cmd, undefined])
})

// CLONE-ASK code review round 2 (fb704ff): a `#` comment desyncs the quote tracking, so any comment outside a heredoc
// body turns every removal off; a heredoc body (a markdown `# title`) does not count.
test('cloneAsk: a comment outside a heredoc body keeps the whole command analyzed', () => {
  for (const cmd of [
    `echo ok # "\necho "\ncat <<'EOF'\n"\n${BODY}\nEOF`, // example A: bash runs the clone
    `git commit --allow-empty -m x # -m "$(cat <<'EOF'\n${BODY}; (echo "\nEOF\n)"`, // example B
    `echo ok ;# "\necho "\ncat <<'EOF'\n"\n${BODY}\nEOF`, `echo ok &# "\necho "\ncat <<'EOF'\n"\n${BODY}\nEOF`, `(# "\necho "\ncat <<'EOF'\n"\n${BODY}\nEOF`,
    `cat <<'EOF' > f\nbody\nEOF\necho ok # "\necho "\ncat <<'EOF'\n"\n${BODY}\nEOF`, // a comment after a removable heredoc
    `echo "x" # c\n${BODY}`, `git commit -m "x" # c\n${BODY}`,
  ]) expect([cmd, cloneAsk(cmd) !== undefined]).toEqual([cmd, true])
  for (const cmd of [ // a body is not scanned
    `cat > f <<'EOF'\n# title\n## more\ntext ${BODY}\nEOF`, `cat <<"EOF" > f\n  # not a comment ${BODY}\nEOF\nls`,
    `git commit -m "$(cat <<'EOF'\n# Summary\n${BODY}\nEOF\n)"`, `gh pr create --body "$(cat <<'EOF'\n## Summary\n# x\n${BODY}\nEOF\n)"`,
  ]) expect([cmd, cloneAsk(cmd)]).toEqual([cmd, undefined])
})

// CLONE-ASK code review round 3 (11d0c14): a `#` after `)` `<` `>` `{` `}` is a comment too, and `.` / the runners count after
// `then` `do` `else` `{` `(` `&&` `||`, not only first in the segment.
test('cloneAsk: a comment after `)` `<` `>` `{` `}` keeps the whole command analyzed', () => {
  const tail = `"\necho "\ncat <<'EOF'\n"\n${BODY}\nEOF`
  for (const cmd of [`(echo ok)# ${tail}`, `echo ok>#${tail}`, `cat < f# ${tail}`.replace('f#', '#'), `{ echo ok; }# ${tail}`, `{# ${tail}`, `echo ok;}# ${tail}`,
    `echo \${#x} "${BODY}"`, `echo ok >f #${tail}`])
    expect([cmd, cloneAsk(cmd) !== undefined]).toEqual([cmd, true])
})

test('cloneAsk: an interpreter or `.` after a keyword, brace, subshell or && || turns the text removal off', () => {
  const words = ['. ./f', 'source ./f', 'eval x', 'exec x', 'bash', 'sh', 'zsh', 'dash', 'ksh', 'fish', 'python3', 'node', 'deno', 'bun', 'perl', 'ruby', 'php',
    'xargs', 'ssh', 'env', 'command', 'builtin', 'hash', 'enable', 'trap x', 'alias a=b', 'unalias cat', 'function f', 'printf -v x y', 'read x', 'f() { :; }']
  for (const pre of ['', 'then ', 'do ', 'else ', 'elif ', '{ ', '( ', 'true && ', 'false || ', '! ', 'while ', 'if '])
    for (const w of words) {
      const cmd = `${pre}${w}; echo "${BODY}"`
      expect([cmd, cloneAsk(cmd) !== undefined]).toEqual([cmd, true])
    }
  // control: `git add .` is not a `.` command, so the commit text still goes
  expect(cloneAsk(`git add . && git commit -m "${BODY}"`)).toBe(undefined)
})

// CLONE-ASK code review round 5 (08493f8): `git -C <dir> commit` and a plain `NAME=value` before the command are text commands.
test('cloneAsk: git -C and a harmless assignment before a text command are text', () => {
  const msg = (pre: string) => `${pre}git commit -m "$(cat <<'EOF'\n${BODY}\nEOF\n)"`
  for (const cmd of [
    msg('').replace('git commit', 'git -C repo commit'), msg('GIT_AUTHOR_NAME=x '), `X="a b" git commit -F - <<'EOF'\n${BODY}\nEOF`, msg('GIT_AUTHOR_NAME=x GIT_AUTHOR_EMAIL=a@b.c '),
    msg('LANG=C ').replace('git commit', 'git -C /tmp/r commit'), `git -C repo commit -F - <<'EOF'\n${BODY}\nEOF`, `GIT_COMMITTER_DATE=2020 git tag -a v1 -F - <<'EOF'\n${BODY}\nEOF`,
    `git -C ../r -C x commit -F - <<'EOF'\n${BODY}\nEOF`, `GIT_AUTHOR_NAME="Some One" GIT_AUTHOR_EMAIL=a@b.c git -C /tmp/r commit -m "${BODY}"`,
    `echo "${BODY}" | GIT_AUTHOR_NAME=x git commit -F -`, `gh pr create --body "${BODY}"`.replace('gh', 'GH_REPO=o/r gh'),
  ]) expect([cmd, cloneAsk(cmd)]).toEqual([cmd, undefined])
  for (const n of ['PATH', 'BASH_ENV', 'ENV', 'GIT_EXEC_PATH', 'GIT_SSH', 'GIT_SSH_COMMAND', 'GIT_ASKPASS', 'LD_PRELOAD', 'LD_LIBRARY_PATH', 'IFS', 'GIT_CONFIG_COUNT', 'GIT_EDITOR', 'EDITOR'])
    for (const cmd of [`${n}=x git commit -F - <<'EOF'\n${BODY}\nEOF`, msg(`${n}=x `), `${n}=x git commit -m "${BODY}"`]) expect([cmd, cloneAsk(cmd) !== undefined]).toEqual([cmd, true])
  for (const cmd of [
    `X=$(foo) git commit -F - <<'EOF'\n${BODY}\nEOF`, 'X=`foo` git commit -F - <<\'EOF\'\n' + BODY + '\nEOF', `X=$Y git commit -F - <<'EOF'\n${BODY}\nEOF`,
    `git -C $(pwd) commit -F - <<'EOF'\n${BODY}\nEOF`, `git -C "$(pwd)" commit -F - <<'EOF'\n${BODY}\nEOF`, `git -c user.name=x commit -F - <<'EOF'\n${BODY}\nEOF`,
    `git -C a -c alias.x=y commit -F - <<'EOF'\n${BODY}\nEOF`, `git -C repo status <<'EOF'\n${BODY}\nEOF`, `git -C commit <<'EOF'\n${BODY}\nEOF`,
    msg('').replace('git commit', 'git -c x=y commit'), msg('').replace('git commit', 'git -C $(pwd) commit'), `X=$(foo) git commit -m "${BODY}"`,
  ]) expect([cmd, cloneAsk(cmd) !== undefined]).toEqual([cmd, true])
})

// CLONE-ASK code review round 6 (d7f5764): `$'..'` and `$".."` hide quotes from the readers, so they turn all removal off;
// and `-C "$REPO"` is a plain path argument.
test('cloneAsk: ANSI-C and translated quotes outside a heredoc body turn the removal off', () => {
  for (const cmd of [`cat $'a\\'b' # ' <<'EOF'\n${BODY}\nEOF`, `echo $'x\\'y' # ' <<'EOF'\n${BODY}\nEOF`, `echo $"x\\"y" # " <<'EOF'\n${BODY}\nEOF`,
    `echo $'x' ; cat <<'EOF'\n${BODY}\nEOF`, `echo $"x" ; git commit -m "$(cat <<'EOF'\n${BODY}\nEOF\n)"`, `cat $'a' <<'EOF' | cat\n${BODY}\nEOF\necho $'x'`])
    expect([cmd, cloneAsk(cmd) !== undefined]).toEqual([cmd, true])
  // a body is not scanned, and inside double quotes `$'` is plain text
  for (const cmd of [`cat > f <<'EOF'\ntext ${BODY} $'x\\'y' $"z"\nEOF`, `git commit -m "$(cat <<'EOF'\n$'a\\'b' ${BODY}\nEOF\n)"`])
    expect([cmd, cloneAsk(cmd)]).toEqual([cmd, undefined])
})

test('cloneAsk: git -C with a plain variable or quoted path is text; a command or default in it is not', () => {
  const tail = `<<'EOF'\n${BODY}\nEOF`, msg = (c: string) => `git ${c} commit -m "$(cat <<'EOF'\n${BODY}\nEOF\n)"`
  for (const cmd of [`git -C "$REPO" commit -F - ${tail}`, `git -C "\${REPO}" commit -F - ${tail}`, `git -C 'my repo' commit -F - ${tail}`, `git -C "my repo" commit -F - ${tail}`,
    `git -C $REPO commit -F - ${tail}`, `git -C "$A/sub" tag -F - ${tail}`, msg('-C "$REPO"'), msg(`-C "\${REPO}"`), msg("-C 'my repo'"), msg('-C "a b"'),
    `GIT_AUTHOR_NAME="x y" git -C "$REPO" commit -m "${BODY}"`])
    expect([cmd, cloneAsk(cmd)]).toEqual([cmd, undefined])
  for (const cmd of [`git -C "$(x)" commit -F - ${tail}`, `git -C "\${X:-y}" commit -F - ${tail}`, `git -C "\${!x}" commit -F - ${tail}`, 'git -C "`x`" commit -F - ' + tail,
    msg('-C "$(x)"'), msg('-C "${X:-y}"'), msg('-C "${!x}"'), `git -C "$(x)" commit -m "${BODY}"`, `git -c x=y -C "$R" commit -F - ${tail}`])
    expect([cmd, cloneAsk(cmd) !== undefined]).toEqual([cmd, true])
})

// CLONE-ASK code review round 7 (7f2d926).
test('cloneAsk: an unquoted heredoc delimiter expands its body, so it turns all removal off', () => {
  for (const cmd of [`cat <<EOF\ncat <<'X'\n$(${BODY})\nX\nEOF`, `cat <<-EOF\n\tcat <<'X'\n$(${BODY})\n\tX\n\tEOF`, `cat <<EOF\ncat <<'X'\n\`${BODY}\`\nX\nEOF`,
    `cat <<\\EOF\ncat <<'X'\n${BODY}\nX\nEOF`, `cat <<E.OF\ncat <<"X"\n$(${BODY})\nX\nE.OF`, `cat <<EOF > f\ncat <<'X'\n$(${BODY})\nX\nEOF`,
    `x=$[1<<2]\ncat <<'EOF'\n${BODY}\nEOF\n${BODY}`])
    expect([cmd, cloneAsk(cmd) !== undefined]).toEqual([cmd, true])
  for (const cmd of [`cat > f <<'EOF'\ntext ${BODY}\nEOF`, `cat > f <<-'EOF'\n\ttext ${BODY}\n\tEOF`, `cat <<"EOF" > f\n${BODY} $(x)\nEOF`, `git commit -F - <<'EOF'\n${BODY}\nEOF`])
    expect([cmd, cloneAsk(cmd)]).toEqual([cmd, undefined])
})

test('cloneAsk: text written to a file and run in the same command keeps the whole command analyzed', () => {
  const w = `printf '%s\\n' '${BODY}' > x.sh && chmod +x x.sh && `
  for (const cmd of [`${w}./x.sh`, `${w}"/bin/sh" x.sh`, `${w}../x.sh`, `${w}/tmp/x.sh`, `${w}~/x.sh`, `${w}$D/x.sh`, `${w}"$D"/x.sh`, `${w}make -f x.sh`,
    `echo "${BODY}" > f.awk && awk -f f.awk`, `echo "${BODY}" > f.awk && gawk -f f.awk`, `echo "${BODY}" > x.sed && sed -f x.sed y`, `echo "${BODY}" > x; find . -name x -exec cat {} +`,
    `echo "${BODY}" | tee x.sh; if true; then ./x.sh; fi`, `echo "${BODY}" > x.sh; { ./x.sh; }`, `echo "${BODY}" > x.sh; >/dev/null ./x.sh`, `echo "${BODY}" > x.sh; FOO=1 ./x.sh`])
    expect([cmd, cloneAsk(cmd) !== undefined]).toEqual([cmd, true])
  for (const cmd of [`cat > f <<'EOF'\ntext ${BODY}\nEOF`, `git commit -m "${BODY}"`, `dh memory write "${BODY}"`, `go test ./... && git commit -m "${BODY}"`,
    `mkdir -p x && cat > x/y <<'EOF'\n${BODY}\nEOF`, `cd /tmp && git commit -m "${BODY}"`, `find . -name x && echo "${BODY}"`, `echo "${BODY}" > notes.txt`,
    `git add . && git commit -m "${BODY}"`, `ls ./x && echo "${BODY}"`, `cat ./x > /tmp/y && echo "${BODY}"`])
    expect([cmd, cloneAsk(cmd)]).toEqual([cmd, undefined])
})

// CLONE-ASK code review round 8 (c4aebdf).
test('cloneAsk: a wrapper, an unknown command with a path, or a write to a script or hook keeps the command analyzed', () => {
  const w = `printf '%s\\n' '${BODY}' > x.sh && chmod +x x.sh && `
  const wrappers = ['nohup', 'sudo', 'doas', 'timeout 9', 'nice', 'ionice', 'setsid', 'watch', 'stdbuf -o0', 'time', 'strace', 'ltrace', 'chroot /', 'unshare', 'flock /tmp/l',
    'script -qc', 'parallel', 'at now', 'batch', 'su -c']
  for (const cmd of [...wrappers.map(x => `${w}${x} ./x.sh`), ...wrappers.map(x => `echo "${BODY}"; ${x} sh`),
    `printf '%s' '${BODY}' > .git/hooks/pre-commit; chmod +x .git/hooks/pre-commit; git commit -m x`, `echo "${BODY}" | tee .husky/pre-commit; git commit -m x`,
    `cat > .git/config <<'EOF'\n[x]\n${BODY}\nEOF\ngit status`, `echo "${BODY}" > "/repo/.git/hooks/x"; git log`,
    `echo "${BODY}" > /repo/.git/hooks/post-merge; git pull`, `echo "${BODY}" | tee -a .husky/a b; git checkout x`, `echo "${BODY}" > ~/.gitattributes; git diff`,
    `somecmd ./x.sh; echo "${BODY}"`, `xyz /tmp/a; echo "${BODY}"`, `foo $D/x; echo "${BODY}"`, `foo ~/x; echo "${BODY}"`, `foo ../x; echo "${BODY}"`])
    expect([cmd, cloneAsk(cmd) !== undefined]).toEqual([cmd, true])
  for (const cmd of [`go test ./... && git commit -m "${BODY}"`, `git commit -m "${BODY}"`, `dh memory write "${BODY}"`, `mkdir -p x && cat > x/y <<'EOF'\n${BODY}\nEOF`,
    `cat > /tmp/y <<'EOF'\n${BODY}\nEOF`, `cd /tmp && git commit -m "${BODY}"`, `ls ./x && echo "${BODY}"`, `find . -name x && echo "${BODY}"`, `cp ./a /tmp/b && echo "${BODY}"`,
    `rm -rf /tmp/x && echo "${BODY}"`, `chmod +x ./x && echo "${BODY}"`,`cat > f <<'EOF'\n${BODY}\nEOF`, `echo "${BODY}" > notes.md`,
    `echo "${BODY}" > "$T/criterio.md"`, `printf '%s' '${BODY}' >> run.py`, `echo "${BODY}" > x.rb`, `echo "${BODY}" | tee a.bash b.zsh`,`printf '%s' "${BODY}" | tee log.txt`, `mkdir -p /tmp/x && cat > /tmp/x/TASK.md <<'EOF'\n${BODY}\nEOF`])
    expect([cmd, cloneAsk(cmd)]).toEqual([cmd, undefined])
})

test('cloneAsk: every interpreter, runner and package runner turns the removal off', () => {
  for (const r of ['bash', 'sh', 'zsh', 'dash', 'ksh', 'ksh93', 'rbash', 'fish', 'csh', 'tcsh', 'python3', 'python', 'node', 'deno', 'bun', 'bunx', 'perl', 'ruby', 'php', 'lua', 'lua5.4',
    'pwsh', 'powershell', 'tclsh', 'busybox', 'expect', 'tsx', 'ts-node', 'npx', 'pnpx', 'uvx', 'pipx', 'xargs', 'ssh', 'env', 'make', 'awk', 'gawk', 'sed']) {
    const cmd = `${r} x; echo "${BODY}"`
    expect([cmd, cloneAsk(cmd) !== undefined]).toEqual([cmd, true])
  }
})

// CLONE-ASK code review round 9 (dd23cc5): one structural rule. A file write plus any command outside a short text and
// read list keeps the whole command analyzed; `$(` or a backtick inside double quotes cannot be tracked.
test('cloneAsk: a file write next to a command that can run it keeps the command analyzed', () => {
  const cl = `{"scripts":{"x":"${BODY}"}}`
  for (const cmd of [`cat > package.json <<'EOF'\n${cl}\nEOF\nnpm run x`, `cat > ~/.gitconfig <<'EOF'\n[alias]\n  y = !${BODY}\nEOF\ngit y`,
    `cat > x.go <<'EOF'\n// ${BODY}\nEOF\ngo run x.go`, `cat > build.rs <<'EOF'\n// ${BODY}\nEOF\ncargo run`, `cat > Dockerfile <<'EOF'\nRUN ${BODY}\nEOF\ndocker build .`,
    `printf '%s' '${BODY}' > .git/hooks/pre-commit; chmod +x .git/hooks/pre-commit; git commit -m x`, `echo "${BODY}" > .git/config; git status`,
    `echo "${BODY}" | tee .husky/pre-commit; git commit -m x`, `echo "${BODY}" > ~/.gitconfig; git status`, `echo "${BODY}" > f && go test ./...`, `echo "${BODY}" > f && make`,
    `echo "${BODY}" > f && git foo`, `echo "${BODY}" > f && git -C x fsck`, `find . -name x > l; echo "${BODY}"`, `tree > l; echo "${BODY}"`, `foo > /tmp/y; echo "${BODY}"`,
    `echo "${BODY}" | tee a.txt | gh pr view 1`, `echo "${BODY}" >> f; bar`])
    expect([cmd, cloneAsk(cmd) !== undefined]).toEqual([cmd, true])
  for (const cmd of [`cat > f <<'EOF'\n${BODY}\nEOF`, `mkdir -p x && cat > x/y <<'EOF'\n${BODY}\nEOF`, `cat > /tmp/y <<'EOF'\n${BODY}\nEOF\ngit add . && git branch`,
    `dh memory write "${BODY}"`, `printf '%s' "${BODY}" | dh triagem antes --pedido-stdin > /dev/null`, `echo "${BODY}" > f && git add -A && git ls-files`, `git commit -m "${BODY}"`,
    `echo "${BODY}" 2>&1 | tee log.txt`, `go test ./... && git commit -m "${BODY}"`, `echo "${BODY}" 2>/dev/null; echo ok >/dev/null`, `git commit -m "$(cat <<'EOF'\n${BODY}\nEOF\n)"`,
    `echo "${BODY}" >&2; git commit -m x`, `echo "${BODY}" 2>&1 >&-; git status`, `cat > $T/criterio.md <<'EOF'\n${BODY}\nEOF\nprintf '%s' x | head -n 3`])
    expect([cmd, cloneAsk(cmd)]).toEqual([cmd, undefined])
})

// CLONE-ASK extended round (293d3b9): the file-write rule reads the whole text (`>&f`, `>|f`, `&>f`), a git verb that runs a hook
// or helper counts as a command that can run the written file, and the destination lists are gone.
test('cloneAsk: a write by any redirection form, then a git verb that runs hooks or a changed directory, keeps the command analyzed', () => {
  const t = `'${BODY}'`
  for (const cmd of [`echo ${t} >&.git/hooks/pre-commit; chmod +x .git/hooks/pre-commit; git commit -m x`, `echo ${t} >&x.go && go run x.go`, `echo ${t} >|x.go && go run x.go`,
    `echo ${t} &>x.go && go run x.go`, `echo ${t} &>>x.go && make`, `echo ${t} 2>x.go && make`, `echo ${t} >| f; git commit -m x`, `echo ${t} 1>>f; git status`,
    `cd .git/hooks && cat > pre-commit <<'EOF'\n${BODY}\nEOF\nchmod +x pre-commit && cd ../.. && git commit -m x`, `H=.git/hooks; cat > $H/pre-commit <<'EOF'\n${BODY}\nEOF\ngit commit -m x`,
    `pushd .git/hooks; echo ${t} > pre-commit; popd; git checkout x`, `cd .git/hooks && echo ${t} > pre-commit`, `echo ${t} > .githooks/pre-commit; chmod +x .githooks/pre-commit; git commit -m x`,
    `cat > /tmp/y <<'EOF'\n${BODY}\nEOF\ngit add . && git commit -m "x"`, `echo ${t} > f && git commit -m x`, `echo ${t} > f && git status`, `echo ${t} > f; git stash; git switch x`,
    `echo ${t} > f; git log`, `echo ${t} > f; git diff`, `echo ${t} > f; git pull`, `echo ${t} > f; git rebase x`, `echo ${t} > f; git fsck`,
    `GH_EDITOR=ed gh pr create -e <<'EOF'\n${BODY}\nEOF`, `GH_PAGER=x gh pr create -F - <<'EOF'\n${BODY}\nEOF`, `BROWSER=x gh issue create -F - <<'EOF'\n${BODY}\nEOF`, `GH_BROWSER=x gh pr create -F - <<'EOF'\n${BODY}\nEOF`])
    expect([cmd, cloneAsk(cmd) !== undefined]).toEqual([cmd, true])
})

test('cloneAsk: a gh download written inside sh -c, bash -c or eval asks', () => {
  for (const cmd of [`sh -c 'gh release download v1 --archive=zip -R o/r'`, 'bash -c "gh api repos/o/r/$T"', `bash -c 'gh api repos/o/r/$T'`, `eval 'gh release download v1 -A zip -R o/r'`,
    `sh -c 'gh api "$E"'`, `sh -c 'T=tarball; gh api repos/o/r/$T'`, `ssh h 'gh release download --archive zip'`, `eval "gh api repos/o/r/\\$T"`])
    expect([cmd, cloneAsk(cmd) !== undefined]).toEqual([cmd, true])
  for (const cmd of [`sh -c 'gh pr view 1'`, `bash -c "gh api repos/o/r/pulls/1"`, `echo 'gh api repos/o/r/$T'`, `sh -c 'gh release download v1 -p "*.zip"'`])
    expect([cmd, cloneAsk(cmd)]).toEqual([cmd, undefined])
})

test('cloneAsk: `$(` or a backtick inside double quotes turns the removal off', () => {
  for (const cmd of [`echo "$(echo ")" # "\n)"; ${BODY}`, `echo "$(true)"; cat <<'EOF'\n${BODY}\nEOF`, 'echo "`true`"; cat <<\'EOF\'\n' + BODY + '\nEOF',
    `echo "a $(b)"\ncat > f <<'EOF'\n${BODY}\nEOF`])
    expect([cmd, cloneAsk(cmd) !== undefined]).toEqual([cmd, true])
  expect(cloneAsk(`git commit -m "$(cat <<'EOF'\n${BODY}\nEOF\n)"`)).toBe(undefined) // the usual message form stays text
})

// CLONE-ASK code review round 4 (202d9c0).
test('cloneAsk: each of `<` `>` `)` `}` `;` `&` `|` `(` `{` right before a # is a comment', () => {
  for (const c of ['<', '>', ')', '}', ';', '&', '|', '(', '{']) {
    const cmd = `echo ok${c}# "\necho "\ncat <<'EOF'\n"\n${BODY}\nEOF`
    expect([cmd, cloneAsk(cmd)]).toEqual([cmd, 'o/r'])
  }
})

test('cloneAsk: a `.` command after a redirection, assignment or brace turns the removal off; a path `.` does not', () => {
  for (const cmd of [`>/dev/null . ./f; echo "${BODY}"`, `> /dev/null . ./f; echo "${BODY}"`, `2>&1 . ./f; echo "${BODY}"`, `X=1 . ./f; echo "${BODY}"`,
    `{ :; } . ./f; echo "${BODY}"`, `true && >x . ./f; echo "${BODY}"`, `. ./f; echo "${BODY}"`, `echo . ; echo "${BODY}"`, `then . ./f; echo "${BODY}"`])
    expect([cmd, cloneAsk(cmd) !== undefined]).toEqual([cmd, true])
  for (const cmd of [`git add . && git commit -m "${BODY}"`, `go test ./... && git commit -m "${BODY}"`, `ls . ; echo "${BODY}"`, `cd . && echo "${BODY}"`,
    `find . -name x; echo "${BODY}"`, `grep -r x . | cat > f; printf '%s' "${BODY}"`, `GIT_DIR=x git add . ; git commit -m "${BODY}"`, `cp a . && echo "${BODY}"`])
    expect([cmd, cloneAsk(cmd)]).toEqual([cmd, undefined])
})

test('cloneAsk: a rejected message heredoc does not make the scan quadratic', { timeoutMs: 30_000 }, () => {
  const rep = (n: number) => `x -m "$(cat <<'EOF'\na\nEOF\n)"\n`.repeat(n) + BODY // `x` is no commit: every match is rejected
  const t0 = performance.now(), r = cloneAsk(rep(8000)), ms = performance.now() - t0
  expect([r, ms < 2000]).toEqual(['o/r', true]) // generous: a loaded CI runner is slow, a quadratic scan here takes much longer
  expect(scalesLinearly(n => cloneAsk(rep(n)), 2000)).toBe(true)
})

// CLONE-ASK code review round 2: regexes with quadratic backtracking. Each input ends in a real clone and must still ask.
test('cloneAsk: pathological quotes and digits run fast and still ask', { timeoutMs: 30_000 }, () => {
  const inputs = [
    '"\\'.repeat(20000) + '\n' + BODY, `cat ${'"\\'.repeat(20000)} <<'EOF'\n${BODY}\nEOF`, `echo ${"'\"\\".repeat(20000)}; ${BODY}`,
    `cat <<'EOF' ${'1'.repeat(50000)}\nEOF\n${BODY}`, `cat <<'EOF' ${'1'.repeat(50000)} > ${'2'.repeat(50000)}\nEOF\n${BODY}`, `${'1'.repeat(50000)}\n${BODY}`,
  ]
  for (const cmd of inputs) {
    const t0 = performance.now(), r = cloneAsk(cmd), ms = performance.now() - t0
    expect([cmd.slice(0, 30), r, ms < 2000]).toEqual([cmd.slice(0, 30), 'o/r', true])
  }
})

test('cloneAsk: text stripping runs in linear time and keeps a real clone',{ timeoutMs: 30_000 }, () => {
  const real = '\n' + BODY
  const heredocs = (n: number) => "cat <<'EOF'\n".repeat(n) + BODY // no terminator: the clone is body text, and it asks
  expect(cloneAsk(heredocs(5000))).toBe('o/r')
  expect(scalesLinearly(n => cloneAsk(heredocs(n)), 2000)).toBe(true)
  const msgs = (n: number) => "git commit -m \"$(cat <<'EOF'\nx\nEOF\n)\" ".repeat(n) + real
  expect(cloneAsk(msgs(3000))).toBe('o/r')
  expect(scalesLinearly(n => cloneAsk(msgs(n)), 1500)).toBe(true)
  const open = (n: number) => "git commit -m \"$(cat <<'EOF'\nx\n".repeat(n) + real
  expect(cloneAsk(open(3000))).toBe('o/r')
  expect(scalesLinearly(n => cloneAsk(open(n)), 1500)).toBe(true)
  expect(scalesLinearly(n => cloneAsk('echo "a" '.repeat(n) + real), 5000)).toBe(true)
  expect(cloneAsk('git commit -m "x" -m "y" '.repeat(3000) + real)).toBe('o/r')
  expect(scalesLinearly(n => cloneAsk('git commit -m "x" -m "y" '.repeat(n) + real), 5000)).toBe(true)
})
