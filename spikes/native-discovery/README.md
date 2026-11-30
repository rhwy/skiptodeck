# Native YouTube discovery probe

This is a research executable for SA-001 C01/C02, not the Sliders product CLI. It obtains metadata and English captions, reads bounded video/audio streams, and emits JSON Lines without signed URLs or transcript text. It makes no subprocess calls. The pinned module is kkdai/youtube v2.10.8; Go 1.26 or newer is required to build it.

```sh
go mod download
CGO_ENABLED=0 go vet ./...
CGO_ENABLED=0 go build -o /tmp/sliders-native-probe .
PATH=/nonexistent /tmp/sliders-native-probe --timeout 20s JNexz3Tbiu8 rFejpH_tAHM jNQXAC9IVRw
```

Default stream reads are limited to 1 MiB. Successful prefix reads do not demonstrate complete downloads. Each stage has its own timeout, and the executable exits 1 if any stage fails. It emits failure records without deleting useful evidence.

For a bounded full-file experiment, use an empty directory outside this repository. A 128 MiB cap per selected stream was sufficient for the sample at the observed time:

```sh
PATH=/nonexistent /tmp/sliders-native-probe \
  --timeout 45s --stream-bytes 134217728 \
  --player-params 2AMB --save-streams /tmp/sliders-native-media \
  JNexz3Tbiu8
```

Saved files use exclusive creation and restrictive permissions. Repeat experiments need a different empty output directory. Incomplete files are retained for diagnosis. Check `complete_by_reported_size` and decode the result before treating it as usable media. The command without `--player-params 2AMB` failed during the complete-read experiment; retain that outcome when assessing the successful run.

The probe uses upstream caption selection, which prefers automatic tracks, and only records structural caption counts. A production adapter must implement the requirements' manual-first policy and preserve raw caption bytes. The probe's selection and stage schema are not the proposed product contract.

See [the evidence index](../../docs/evidence/discovery/README.md) for native builds, full media checks, ASR commands, source versions and limitations. Do not commit generated media, model weights, executable files or upstream clones.
