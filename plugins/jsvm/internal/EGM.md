# internal

## Overview

Private code of the `jsvm` plugin: the TypeScript declarations of the JS runtime and their generator. It has no source files of its own.

## Subdirectories & Boundaries

- types: [types/EGM.md](./types/EGM.md) - program that generates `types.d.ts` (`make jstypes`). Its `generated` child package embeds the file.
