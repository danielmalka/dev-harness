import { expect, test } from 'claude-code/testing'
import { cloneAsk } from './gh-guard.ts'

// Linear time, robust to a loaded machine (card 371: a fixed 1 s ceiling failed at 2.27 s under load): the best of 3
// runs at n and at 4n. A linear check grows about 4x, a quadratic one about 16x; it fails only when 4n is both slow
// (over 1.5 s) and grew 9x or more, so load slows both sizes alike and does not fail it.
function scalesLinearly(run: (n: number) => void, n: number): boolean {
  const best = (m: number) => Math.min(...[0, 1, 2].map(() => { const t0 = performance.now(); run(m); return performance.now() - t0 }))
  const t1 = best(n), t4 = best(4 * n)
  return t4 < 1500 || t4 / Math.max(t1, 1) < 9
}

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
    'echo "x" a#b', // a `#` inside a word is no comment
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
  for (const cmd of [`cat > f <<'EOF'\n${BODY}\nEOF`, `mkdir -p x && cat > x/y <<'EOF'\n${BODY}\nEOF`, `cat > /tmp/y <<'EOF'\n${BODY}\nEOF\nls /tmp`,
    `dh memory write "${BODY}"`, `printf '%s' "${BODY}" | dh triagem antes --pedido-stdin > /dev/null`, `echo "${BODY}" > f && ls -l f`, `git commit -m "${BODY}"`,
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

// CLONE-ASK extended round 2 (9b64dd0): a git helper (a clean filter, core.fsmonitor, a textconv, gpg.program) runs from ANY git verb
// after a file write, so any git next to a file write keeps the command analyzed.
test('cloneAsk: any git command next to a file write keeps the command analyzed', () => {
  const cfg = (section: string, key: string, after: string) => `cat <<'EOF' >> .git/config\n[${section}]\n\t${key} = ${BODY}; cat\nEOF\n${after}`
  for (const cmd of [cfg('filter "x"', 'clean', `echo '* filter=x' > .gitattributes && git add .`), cfg('core', 'fsmonitor', 'git status'), cfg('core', 'fsmonitor', 'git add .'),
    cfg('diff "x"', 'textconv', 'git show'), cfg('gpg', 'program', 'git tag -s v1'), `echo "${BODY}" > f && git add -A`, `echo "${BODY}" > f && git rev-parse HEAD`,
    `echo "${BODY}" > f && git ls-files`, `echo "${BODY}" > f && git branch`, `echo "${BODY}" > f && git tag v1`, `echo "${BODY}" > f && git show`, `echo "${BODY}" > f && git -C d add x`])
    expect([cmd, cloneAsk(cmd) !== undefined]).toEqual([cmd, true])
  for (const cmd of [`git commit -m "$(cat <<'EOF'\n${BODY}\nEOF\n)"`, `git -C d commit -m "${BODY}"`, `git add . && git commit -m "${BODY}"`, `dh memory write "${BODY}"`])
    expect([cmd, cloneAsk(cmd)]).toEqual([cmd, undefined])
})

test('cloneAsk: the gh text of a shell string is read, other commands keep the base behavior', () => {
  for (const cmd of ['grep -r "gh api $X" docs/', `gh api -f body='a $x' repos/o/r/issues`, `git log --grep="gh api $X"`, `gh api repos/o/r/issues -f "title=a $X"`])
    expect([cmd, cloneAsk(cmd)]).toEqual([cmd, undefined])
  for (const cmd of ['bash -c "gh api repos/o/r/$T"', `sh -c 'gh release download v1 --archive=zip -R o/r'`, `su -c 'gh api repos/o/r/$T'`, `ssh h "gh api repos/o/r/$T"`,
    `xargs -I{} sh -c 'gh release download --archive zip' < f`, `nohup bash -c 'gh api repos/o/r/$T'`, `timeout 9 sh -c "gh api repos/o/r/$T"`])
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
  expect(cloneAsk(rep(8000))).toBe('o/r')
  expect(scalesLinearly(n => cloneAsk(rep(n)), 2000)).toBe(true)
})

// CLONE-ASK code review round 2: regexes with quadratic backtracking. Each input ends in a real clone and must still ask.
test('cloneAsk: pathological quotes and digits run fast and still ask', { timeoutMs: 30_000 }, () => {
  // Each input grows with n; the scale check (best of 3 at n and at 4n, see scalesLinearly) does not depend on the clock of the machine.
  const inputs: [string, number, (n: number) => string][] = [
    ['quote and backslash', 5000, n => '"\\'.repeat(n) + '\n' + BODY], ['quotes in a heredoc line', 5000, n => `cat ${'"\\'.repeat(n)} <<'EOF'\n${BODY}\nEOF`],
    ['mixed quotes', 5000, n => `echo ${"'\"\\".repeat(n)}; ${BODY}`], ['digits after a heredoc', 12500, n => `cat <<'EOF' ${'1'.repeat(n)}\nEOF\n${BODY}`],
    ['digits around a redirection', 12500, n => `cat <<'EOF' ${'1'.repeat(n)} > ${'2'.repeat(n)}\nEOF\n${BODY}`], ['digits only', 12500, n => `${'1'.repeat(n)}\n${BODY}`],
  ]
  for (const [name, n, make] of inputs) expect([name, cloneAsk(make(4 * n)), scalesLinearly(k => cloneAsk(make(k)), n)]).toEqual([name, 'o/r', true])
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

// CLONE-ASK extended round 7 (29678b9): a quoted heredoc that is NOT removed still has its body read line by line, so a
// `cat <<'X'` inside it was cut out. Any heredoc left with a body keeps the whole command analyzed.
test('cloneAsk: a heredoc that stays keeps every removal off, so a nested one cannot hide a clone', () => {
  const inner = `cat <<'X'\n${BODY}\nX`
  for (const r of ['julia', 'Rscript -', 'java', 'psql', 'osascript', 'ruby', 'php', 'perl', 'unknowncmd', 'python3 -', 'bash', 'sh', 'node', 'sqlite3', 'ed', 'vim -', 'm4', 'irb'])
    for (const cmd of [`${r} <<'EOF'\n${inner}\nEOF`, `${r} <<'EOF'\ngit commit -m "$(cat <<'Y'\n${BODY}\nY\n)"\nEOF`, `x=$(${r} <<'EOF'\n${inner}\nEOF\n)`,
      `${r} <<'EOF' <<'B'\n${inner}\nEOF\nB`, `${r} <<'EOF'\necho "x" ; ${inner}\nEOF`])
      expect([cmd, cloneAsk(cmd) !== undefined]).toEqual([cmd, true])
  for (const cmd of [`cat <<'EOF'\n${BODY}\nEOF`, `dh memory write <<'EOF'\n${BODY}\nEOF`, `git commit -m "$(cat <<'EOF'\n${BODY}\nEOF\n)"`, `cat > f <<'EOF'\n${inner}\nEOF`])
    expect([cmd, cloneAsk(cmd)]).toEqual([cmd, undefined])
})

test('cloneAsk: the interpreters a heredoc usually feeds turn the removal off', () => {
  for (const r of ['julia', 'Rscript', 'R', 'java', 'jshell', 'groovy', 'kotlin', 'scala', 'clojure', 'sqlite3', 'psql', 'mysql', 'osascript', 'gdb', 'lldb', 'ghci', 'irb', 'pry', 'nu',
    'elvish', 'xonsh', 'ex', 'vim', 'vi', 'ed', 'emacs', 'm4']) {
    const cmd = `${r} x; echo "${BODY}"`
    expect([cmd, cloneAsk(cmd) !== undefined]).toEqual([cmd, true])
  }
})

// CLONE-ASK extended round 6 (24ec695): `(?:[^$]|\$\w+)*` had two parses for `$ab`, so a failing value cost 2^N. Each entry
// point below ends in a clone that must still be asked about, and grows with n (scalesLinearly: n against 4n, best of 3).
test('cloneAsk: a long run of $NAME groups ending in `$!` is read in linear time', { timeoutMs: 60_000 }, () => {
  const v = (n: number) => '$ab'.repeat(n) + '$!'
  const inputs: [string, (n: number) => string][] = [
    ['heredoc line', n => `cat "${v(n)}" <<'EOF'\n${BODY}\nEOF\n${BODY}`], ['message window', n => `git commit -m "${v(n)}" -m "$(cat <<'EOF'\n${BODY}\nEOF\n)"\n${BODY}`],
    ['glued value', n => `git commit --message="${v(n)}"\n${BODY}`], ['redirection', n => `cat <<'EOF' > "${v(n)}"\nx\nEOF\n${BODY}`],
    ['unquoted redirection', n => `cat <<'EOF' > ${v(n)}\nx\nEOF\n${BODY}`], ['assignment', n => `X="${v(n)}" cat <<'EOF'\nx\nEOF\n${BODY}`],
  ]
  for (const [name, make] of inputs) expect([name, cloneAsk(make(20000)), scalesLinearly(k => cloneAsk(make(k)), 5000)]).toEqual([name, 'o/r', true])
  for (const cmd of [`cat "$HOME/x" <<'EOF'\n${BODY}\nEOF`, `git commit -m "a $B c" -m "$(cat <<'EOF'\n${BODY}\nEOF\n)"`, `git commit -m "a $B c \${B} ${BODY}"`, `cat <<'EOF' > "$T/\${N}x"\n${BODY}\nEOF`])
    expect([cmd, cloneAsk(cmd)]).toEqual([cmd, undefined])
})

// CLONE-ASK extended round 5 (07871be): a runner name inside a path (`internal/time`, `src/env`) is a directory, not a command.
test('cloneAsk: a runner name glued to a slash in an argument is no runner', () => {
  for (const cmd of [`git add internal/time && git commit -m "${BODY}"`, `cd packages/node && git commit -m "${BODY}"`, `ls src/env && echo "${BODY}"`,
    `git add src/make src/read && git commit -m "${BODY}"`, `cat > docs/env/x.md <<'EOF'\n${BODY}\nEOF`, `git add time/x ./node at/y && git commit -m "${BODY}"`,
    `git add lib/sh bin/bash/ && git commit -m "${BODY}"`, `mkdir -p src/xargs && cat > src/xargs/a <<'EOF'\n${BODY}\nEOF`])
    expect([cmd, cloneAsk(cmd)]).toEqual([cmd, undefined])
  for (const cmd of [`time git status; git commit -m "${BODY}"`, `nohup ./x; echo "${BODY}"`, `env FOO=1 bash -c 'x'; echo "${BODY}"`, `sudo x; git commit -m "${BODY}"`,
    `node x.js; echo "${BODY}"`, `xargs x; echo "${BODY}"`, `/usr/bin/env bash x; echo "${BODY}"`, `/bin/sh x; echo "${BODY}"`, `git add src/time; time x; git commit -m "${BODY}"`])
    expect([cmd, cloneAsk(cmd) !== undefined]).toEqual([cmd, true])
})

// CLONE-ASK extended round 4 (bc8372b): the heredoc delimiter is the whole word, so text glued to a quote is another delimiter.
test('cloneAsk: only a delimiter that is exactly one quoted segment is a heredoc', () => {
  for (const cmd of [`cat <<'A'B\nx\nAB\n${BODY}\nA`, `cat <<"A"B\nx\nAB\n${BODY}\nA`, `cat <<-'A'B\nx\nAB\n${BODY}\nA`, `cat <<'A''B'\nx\nAB\n${BODY}\nA`,
    `cat <<'A'"B"\nx\nAB\n${BODY}\nA`, `cat <<x'y'\nx\nxy\n${BODY}\nx`, `cat <<\\A\nx\nA\n${BODY}\nA`, `cat <<'A'\\ \nx\nA\n${BODY}\nA`, `cat <<'A'x > f\nx\nAx\n${BODY}\nA`,
    `cat <<"A"'B' | cat\nx\nAB\n${BODY}\nA`, `cat <<'A'$X\nx\nA\n${BODY}\nA`])
    expect([cmd, cloneAsk(cmd) !== undefined]).toEqual([cmd, true])
  for (const cmd of [`cat <<'EOF'\n${BODY}\nEOF`, `cat <<"EOF"\n${BODY}\nEOF`, `cat <<-'EOF'\n\t${BODY}\n\tEOF`, `cat <<'EOF' > f\n${BODY}\nEOF`, `cat <<'EOF' | cat\n${BODY}\nEOF`,
    `cat <<'EOF'>f\n${BODY}\nEOF`, `grep x <<'END_1' 2>/dev/null\n${BODY}\nEND_1`])
    expect([cmd, cloneAsk(cmd)]).toEqual([cmd, undefined])
})

// CLONE-ASK extended round 3 (717c6a5): the short "text only" lists shrink to what is provably inert.
test('cloneAsk: sort, uniq, rg and a dh that runs git are not text-only next to a file write', () => {
  const p = `printf '%s\\n' '#!/bin/sh' '${BODY} /tmp/r' > /tmp/p && chmod +x /tmp/p`
  for (const cmd of [`uniq - .git/hooks/pre-commit <<'EOF'\n${BODY}\nEOF\nchmod +x .git/hooks/pre-commit; git commit --allow-empty -m x`, `uniq - f <<'EOF'\n${BODY}\nEOF`,
    `sort -o f <<'EOF'\n${BODY}\nEOF`, `echo "${BODY}" | uniq - out`, `${p} && rg --pre /tmp/p TODO src`, `${p} && sort --compress-program=/tmp/p f`, `echo "${BODY}" > p; rg x`,
    `echo "${BODY}" > f; sort f`, `echo "${BODY}" > f; uniq f`, `echo '[core]' 'fsmonitor = ${BODY}' >> .git/config && dh pacote-cego montar x`, `echo "${BODY}" > f && dh build`,
    `echo "${BODY}" > f && dh doctor`])
    expect([cmd, cloneAsk(cmd) !== undefined]).toEqual([cmd, true])
  for (const cmd of [`grep x <<'EOF'\n${BODY}\nEOF`, `wc -l <<'EOF'\n${BODY}\nEOF`, `tr a b <<'EOF'\n${BODY}\nEOF`, `cut -c1 <<'EOF'\n${BODY}\nEOF`, `head -n 3 <<'EOF'\n${BODY}\nEOF`,
    `tail -n 3 <<'EOF'\n${BODY}\nEOF`, `printf '%s' "${BODY}" | dh triagem antes --id X > /dev/null`, `dh memory write "${BODY}"`, `echo "${BODY}" > f && dh memory write x`,
    `rg x && git commit -m "${BODY}"`, `sort f | uniq && echo "${BODY}"`])
    expect([cmd, cloneAsk(cmd)]).toEqual([cmd, undefined])
})
