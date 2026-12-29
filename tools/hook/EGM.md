# Hook

## Overview
Generic event hooks with a chain of handlers. The app events, the router middlewares, the mailer and the filesystem are built on it.

## Interface
- `Hook[T Resolver]` (`hook.go`): `Bind`, `BindFunc`, `Unbind`, `UnbindAll`, `Length`, `Trigger(event, oneOffHandlerFuncs...)`.
- `Handler[T]`: `Func`, `Id`, `Priority`.
- `Event` (`event.go`): the base to embed in custom events, with `Next()`. `Resolver` is its interface.
- `TaggedHook[T Tagger]` (`tagged.go`): runs a handler only for matching tags. `NewTaggedHook(hook, tags...)`, `CanTriggerOn`, `Bind`, `BindFunc`. `Tagger` adds `Tags()` to `Resolver`.

## Invariants
- Each handler must call `e.Next()` to continue. If it does not, the later handlers and the one off functions do not run.
- Handlers run by ascending `Priority`, and in registration order when it is equal. The one off functions of `Trigger` are always last.
- Binding a handler with an existing `Id` replaces the old one. An empty `Id` gets a random value, written to the given handler.
- `Trigger` works on a copy of the handler list, so changes made during a run affect only the next runs.
- `Hook` is safe for concurrent use, but an event value must not be shared by concurrent `Trigger` calls: the chain is stored in the event.
- `TaggedHook` without tags matches everything. If the tags do not match, the handler is skipped and the chain continues.
- `TaggedHook.Bind` changes the `Func` of the given handler, so do not bind the same handler value twice.

## Side Effects
- `Trigger` runs the handlers in the goroutine of the caller. The rest of the package only changes memory, behind a mutex.

## Verification
- Run: `go test ./tools/hook/...`
