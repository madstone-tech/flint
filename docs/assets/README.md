# Documentation assets

## Profile picker recording

`picker.tape` is the VHS source. `picker.gif` is the generated animation.

The tape uses these synthetic files:

- `../../internal/cli/testdata/aws/config`
- `../../internal/cli/testdata/aws/credentials`

The recording invokes `flint > /dev/null`. It does not show a token. It uses an isolated HOME and no network access.

Regenerate the GIF:

```sh
vhs docs/assets/picker.tape
```

Inspect the frames before you commit them. They must not show real account names, tokens, credentials, or host paths.