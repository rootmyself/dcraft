[한국어](copy-tone.md) | English

# English copy tone

Rules for `internal/i18n/catalog/en.yaml` and the English documents
(`docs/install.en.md`, `docs/secrets.en.md`). The Korean rules stay in
[copy-tone.md](copy-tone.md); a Korean string is never judged by this file and an
English string is never judged by that one.

## Scope

Applies to:

- TUI labels, hints, prompts, notices, confirmation and failure text
- CLI help, usage, flag descriptions, errors and next actions
- JSON `message` and `next_actions` fields
- Printed guidance from generated scripts (`say`, `die`)
- English entry documents

Does not apply to:

- Machine values: `category`, `severity`, `outcome`, `action`, flag names,
  approval kinds, section keys, paths, code and command examples
- Another tool's output, shown as the tool wrote it
- Go comments and internal design documents

## Rules

1. A label is a noun phrase with no trailing period: `Stack status`,
   `Data backup`, `Approval required`.
2. A sentence is sentence case and ends with a period. Cause first, then the next
   action: `Docker Desktop is not running. Start Docker Desktop.`
3. Never end a label or hint with a question mark. A decision the reader must
   make is named, not asked: `Run this task` — not `Do you want to run this task?`
4. No exclamation marks. No greetings, encouragement or filler.
5. One space after a period. No double spaces anywhere. No trailing space.
6. Keep commands, flags, paths and machine values exactly as they are, including
   inside a sentence.
7. Prefer `dcraft` as the agent: `dcraft stops the services`, not `the services
   will be stopped`.
8. Use the glossary in [i18n.md](i18n.md#3-glossary). A new term is added there
   before it appears here.

## Length

The TUI is tested at 40, 80, 120 and 200 columns. A label that does not fit 40
columns is a copy bug, not a layout bug: shorten the label rather than widen the
matrix.

| class | ceiling |
|---|---|
| menu label | 18 characters |
| nav section heading | 12 characters |
| badge word | 12 characters |
| hint line | 60 characters |
| table column header | 14 characters |
| one-line summary | 90 characters |
| diagnostic sentence (cause + next action) | 120 characters |

## Before and after

| Korean | Before (too long or wrong shape) | After |
| --- | --- | --- |
| 데이터 백업 | Back up your data | Data backup |
| 승인 필요 | Approval is required | Approval required |
| 스택 상태 확인 | Check the status of the stack | Stack status |
| 결과 표시 불가 | The result cannot be displayed | Result unavailable |
| 다시 실행 안 함 | Did not run again | Not re-run |
| Docker Desktop 시작 | Please start Docker Desktop | Start Docker Desktop |
| 저장 폴더 권한·여유 공간 확인 | Check the permissions and free space of the save folder | Check save folder permissions and free space |
| 서비스 없음 | There are no services | No services |

## Guard

`internal/copyguard` scans `en.yaml` with these rules mechanically:

- no exclamation mark
- no question mark at the end of a label or hint
- no double space and no trailing space
- no trailing period on a key declared as a label
- the length ceiling per key class, taken from the table above

A multi-line block is measured one line at a time, because that is the unit a
terminal wraps. A value that concatenates directly with another value is exempt
from the trailing-space rule: the trailing space is the join, not prose spacing.

The remaining rules are reviewed by a human. The guard catches the shapes that
come back whenever copy is edited quickly; it cannot judge whether a sentence
reads well.

## Review

English copy is drafted by an agent and approved by the maintainer before
`EnglishReady` becomes true. A draft is not shipped because it passes the guard;
the guard only says it is not obviously wrong.
