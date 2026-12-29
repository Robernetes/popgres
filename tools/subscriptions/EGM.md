# Subscriptions

## Overview
The clients and topics of the realtime API: who is connected, what each client listens to and how a message reaches it.

## Interface
- `Broker` (`broker.go`): `NewBroker`, `Register`, `Unregister`, `ClientById`, `Clients`, `ChunkedClients`, `TotalClients`.
- `Client` (`client.go`): the interface with `Id`, `Channel`, `Subscriptions`, `Subscribe`, `Unsubscribe`, `HasSubscription`, `Get`, `Set`, `Unset`, `Send`, `Discard`, `IsDiscarded`.
- `DefaultClient`: `NewDefaultClient()` and `NewDefaultClientWithIdPrefix(prefix)`.
- `SubscriptionOptions`: the `Query` and `Headers` of a topic.
- `Message` (`message.go`): `Name`, `Data`, `WriteSSE(w, eventId)`.

## Invariants
- The channel has no buffer: `Send` waits until the message is read or the client is discarded.
- `Discard` closes the channel and can be called many times. After that, `Send` does nothing.
- `Broker.Unregister` also discards the client. `Register` replaces a client with the same id without discarding it.
- The ids have 40 random characters. With a prefix (the node id in a cluster) the total stays at 40, but there are always at least 20 random characters.
- A topic can have options: `topic?options={"query":{},"headers":{}}`. Header names are changed to snake case, and invalid options are ignored.
- `Subscriptions(prefix)` compares with the topic plus `?`, so `topic?` matches exactly that topic.
- `Unsubscribe()` without arguments removes all the topics.
- `WriteSSE` does not escape line breaks: `Name` and `Data` must have none.

## Side Effects
- Only memory, behind mutexes. `WriteSSE` writes to the given writer.

## Verification
- Run: `go test ./tools/subscriptions/...`
