# Overhead results at v0.1.0

Commit `ba6e2c670189a9893fb9daa9ee0790f10f48f4e1` (the tag `v0.1.0`). Taken from the `[v0.1.0 ba6e2c67]` section of `internal/overhead/baseline.txt`, which was made by running `scripts/overhead.sh` in a clean worktree of that commit: go1.27.2, TinyGo 0.43.0, Darwin arm64, target `waveshare-rp2040-zero`. 13 pairs; the pairs fit, scaledfont, row and shift did not exist yet.

Sizes are bytes of the linked program minus the floor (`size/base`), exact and repeatable. RAM is the linked static RAM (data and bss) only. Cost is via minus direct. Host time was not recorded for this release (it would be a 2 to 3 times noisy figure in any case). The pairs are described in [overhead.md](overhead.md).

| pair | flash via | flash direct | Δ flash | RAM via | RAM direct | Δ RAM | allocs via/direct |
|---|---:|---:|---:|---:|---:|---:|---|
| fill | 544 | 480 | +64 | 0 | 0 | +0 | 0/0 |
| knob | 7232 | 6896 | +336 | 0 | 0 | +0 | 0/0 |
| page | 18192 | 15792 | +2400 | 3800 | 3800 | +0 | 0/0 |
| banded | 44672 | 608 | +44064 | 1336 | 0 | +1336 | 0/0 |
| theme | 2000 | 1024 | +976 | 0 | 0 | +0 | 0/0 |
| button | 7104 | 6240 | +864 | 2712 | 2712 | +0 | 0/0 |
| radio | 7504 | 6064 | +1440 | 2736 | 2736 | +0 | 0/0 |
| label | 6712 | 6888 | -176 | 2792 | 2792 | +0 | 0/0 |
| bar | 7776 | 6640 | +1136 | 2712 | 2712 | +0 | 0/0 |
| hold | -60 | -140 | +80 | -28 | -28 | +0 | 0/0 |
| tabs | 11768 | 10472 | +1296 | 2792 | 2792 | +0 | 0/0 |
| chart | 15456 | 14368 | +1088 | 2712 | 2712 | +0 | 0/0 |
| canvas | 8384 | 7520 | +864 | 0 | 0 | +0 | 0/0 |
