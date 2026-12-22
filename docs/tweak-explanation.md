# Tweak Explanation

## Overview (SteamOS 3.6+)

| Setting | Status on current SteamOS | Label |
|---|---|---|
| Swap file size (16GB) | Overflow behind zram, harmless if you have the space | Recommended |
| Swappiness | Keep **60** with zram, **1** without zram | Recommended |
| Transparent Hugepages `always` | **Already the SteamOS default** (kernel config) | Recommended |
| Shared Memory in THP `advise` | **Already the SteamOS default** | Recommended |
| Compaction Proactiveness `0` | Benefit unproven with current kernels (MGLRU, zram) | EXPERIMENTAL |
| Hugepage Defragmentation `0` | Benefit unproven with current kernels | EXPERIMENTAL |
| Page Lock Unfairness `1` | Benefit unproven with current kernels | EXPERIMENTAL |
| zram page-cluster `0` | Arch Wiki zram tuning, not measured on the Deck | EXPERIMENTAL |
| Swappiness `180` with zram | Arch Wiki zram tuning, not measured on the Deck | EXPERIMENTAL |
| CPU scheduler `scx_lavd` | Shipped by SteamOS but disabled | EXPERIMENTAL |

**EXPERIMENTAL** means: there are no current measurements showing a benefit on the Deck. It may help, do nothing, or
make things worse. Never apply several at once; change one thing, play the same scene again, and compare (MangoHud
frametime graph). The "Recommended" button never applies experimental settings; "Stock" reverts all of them.

## zram (SteamOS 3.6+)

### What It Is

zram is a compressed swap device that lives in RAM. SteamOS creates one with half the RAM size, `zstd` compression
and priority 100, so the kernel uses it **before** the swap file on the SSD (priority -1).

### What This Means for the Tweaks Below

* The swap file is now only an overflow for when RAM *and* zram are full. A large swap file is still a safety net
  for very memory-hungry games, but it matters much less than before.
* A swappiness of 1 tells the kernel to avoid swap almost entirely, which also means avoiding zram. With zram the
  recommended value is Valve's default of 60.
* Resizing the swap file must not use `swapoff -a`, which would also disable zram. CryoUtilities 2.3.0+ only disables
  the swap file itself.


## Swap Size

### What It Is

As per the [Arch Wiki](https://wiki.archlinux.org/title/swap):

```
Linux divides its physical RAM (random access memory) into chunks of memory called pages. Swapping is the process 
whereby a page of memory is copied to the preconfigured space on the hard disk, called swap space, to free up that 
page of memory. The combined sizes of the physical memory and the swap space is the amount of virtual memory available.
```

### Why Did I Change It?

By increasing the swap size, we can do a few things:

* Significantly reduce memory pressure
    * This allows more to be cached while simultaneously allowing for VRAM to inflate a bit more
* Have a stash of "emergency memory" in case physical memory runs low
    * This prevents bulk evictions and distributes memory management across a longer period of time, preventing latency
      spikes

### How It's Done

```bash
sudo swapoff -a
sudo dd if=/dev/zero of=/home/swapfile bs=1G count=SIZE_IN_GB status=none
sudo chmod 0600 /home/swapfile
sudo mkswap /home/swapfile  
sudo swapon /home/swapfile
```

## Swappiness

> **SteamOS 3.6+ with zram:** keep the default of **60** (recommended). **180** is the value the Arch Wiki suggests
> for zram setups and is offered as **EXPERIMENTAL**. The recommendation of **1** below only applies to systems
> without zram.

### What It Does

Also from the [Arch Wiki](https://wiki.archlinux.org/title/swap#Swappiness):

> The swappiness sysctl parameter represents the kernel's preference (or avoidance) of swap space. Swappiness can have
> a value between 0 and 200 (max 100 if Linux < 5.8), the default value is 60. A low value causes the kernel to avoid
> swapping, a high value causes the kernel to try to use swap space, and a value of 100 means IO cost is assumed to be
> equal. Using a low value on sufficient memory is known to improve responsiveness on many systems.

### Why Did I Change It?

By default, the Deck has a very high swappiness of 100, which can lead to data going to swap when there's a lot of
physical memory left.

This can can be bad for two reasons:

* Excessive writes can shorten the life of your drive
* Swap is much slower than memory, and using it slows things down

So, by reducing swap to a lower value, or my recommended value of 1, we can:

1. Ensure that swap is only used at the very last second, when it's really needed
2. Preserve drive health

### How It's Done

```bash
echo VALUE | sudo tee /proc/sys/vm/swappiness
```

## Transparent Hugepages

> **SteamOS 3.6+:** `always` is already the default (the kernel is built with `CONFIG_TRANSPARENT_HUGEPAGE_ALWAYS`),
> so there is nothing to change.

### What It Does

From an [excellent writeup by Emin here](https://xeome.github.io/notes/Transparent-Huge-Pages/):

> When the CPU assigns memory to processes that require it, it typically does so in 4 KB page chunks. Because the CPU’s
> MMU unit actively needs to translate virtual memory to physical memory upon incoming I/O requests, going through all 4
> KB pages is naturally an expensive operation. Fortunately, it has its own TLB cache (translation lookaside buffer),
> which reduces the potential amount of time required to access a specific memory address by caching the most recently
> used memory.

### Why Did I Change It?

As mentioned in the explanation, pages are expensive to allocate. Hugepages are significantly easier to allocate and
look up, and they reduce a lot of stutter when dealing with large amounts of memory.

### How It's Done

```bash
echo always | sudo tee /sys/kernel/mm/transparent_hugepage/enabled
```

## Shared Memory in Transparent Hugepages

> **SteamOS 3.6+:** `advise` is already the default, so there is nothing to change.

### What It Does

As per [the kernel docs](https://www.kernel.org/doc/html/next/admin-guide/mm/transhuge.html#hugepages-in-tmpfs-shmem):

> The mount is used for SysV SHM, memfds, shared anonymous mmaps (of /dev/zero or MAP_ANONYMOUS), GPU drivers’ DRM
> objects, Ashmem.

Essentially, it allows those things to end up in hugepages.

### Why Did I Change It?

For the same reasons as enabling hugepages, this can reduce some latency in memory management.

### How It's Done

```bash
echo advise | sudo tee /sys/kernel/mm/transparent_hugepage/shmem_enabled
```

## Compaction Proactiveness (EXPERIMENTAL)

> These tweaks were measured on SteamOS 3.4 with kernel 5.13. Current SteamOS kernels use MGLRU and zram,
> and there are no new measurements. That is why they are labeled experimental and no longer applied by
> "Recommended".

### What It Does

This feature proactively defragments memory when Linux detects "downtime".

### Why Did I Change It?

Even the  [kernel documentation](https://docs.kernel.org/admin-guide/sysctl/vm.html#compaction-proactiveness) agrees
that this feature has a system-wide impact on performance:

> Note that compaction has a non-trivial system-wide impact as pages belonging to different processes are moved around,
> which could also lead to latency spikes in unsuspecting applications.

Essentially, even though Linux tried to detect the proper time to do compaction, there's _never_ a good time during
gaming, so it's best to disable it.

### How It's Done

```bash
echo 0 | sudo tee /proc/sys/vm/compaction_proactiveness
```

## Hugepage Defragmentation (EXPERIMENTAL)

> These tweaks were measured on SteamOS 3.4 with kernel 5.13. Current SteamOS kernels use MGLRU and zram,
> and there are no new measurements. That is why they are labeled experimental and no longer applied by
> "Recommended".

### What It Does

It's the same thing as proactive compaction, but for hugepages.

### Why Did I Change It?

See the reasons for disabling proactive compaction.

### How It's Done

```bash
echo 0 | sudo tee /sys/kernel/mm/transparent_hugepage/khugepaged/defrag
```

## Page Lock Unfairness (EXPERIMENTAL)

> These tweaks were measured on SteamOS 3.4 with kernel 5.13. Current SteamOS kernels use MGLRU and zram,
> and there are no new measurements. That is why they are labeled experimental and no longer applied by
> "Recommended".

### What It Does

PLU configures how many times a process can try to get a lock on a page before "fair" behavior kicks in, and guarantees
that process access to a page.
See [the commit](https://git.kernel.org/pub/scm/linux/kernel/git/torvalds/linux.git/commit/?id=5ef64cc8987a9211d3f3667331ba3411a94ddc79)
for details.

### Why Did I Change It?

Unfortunately, [it can have negative side effects](https://www.phoronix.com/review/linux-59-fairness), especially in
gaming. Having processes wait repeatedly can cause games to have many issues with stutter, and causes some to sleep
when they shouldn't.

### How It's Done

```bash
echo 1 | sudo tee /proc/sys/vm/page_lock_unfairness
```

## zram Page Cluster (EXPERIMENTAL)

### What It Does

`vm.page-cluster` controls how many pages are read from swap at once (2^n pages, default 3 = 8 pages). Reading ahead
helps on slow disks, but zram has no seek time, so the [Arch Wiki](https://wiki.archlinux.org/title/Zram) suggests 0.

### How It's Done

```bash
echo 0 | sudo tee /proc/sys/vm/page-cluster
```

## CPU Scheduler: scx_lavd (EXPERIMENTAL)

### What It Does

[sched_ext](https://docs.kernel.org/scheduler/sched-ext.html) lets the kernel load a CPU scheduler as a BPF program.
`scx_lavd` (Latency-criticality Aware Virtual Deadline) was developed by Igalia for Valve, specifically for gaming on
the Steam Deck. It prioritizes tasks that are latency-critical, for example the game's render thread.

SteamOS ships it with a preconfigured `scx.service` (`/etc/default/scx`) but leaves it **disabled**. Results vary per
game, which is why it is experimental.

### How It's Done

```bash
sudo systemctl enable --now scx.service    # enable
sudo systemctl disable --now scx.service   # back to the SteamOS default
cat /sys/kernel/sched_ext/state /sys/kernel/sched_ext/root/ops   # verify
```

## ntsync (no tweak needed)

SteamOS 3.7.20+ ships the `ntsync` kernel driver, which implements Windows synchronization primitives in the kernel
and lowers CPU overhead in some games. Nothing has to be configured on the system side; the Proton version decides:

* **GE-Proton10-10 or newer** uses ntsync automatically.
* **Proton 11** (Wine 11) supports ntsync.

The *Status* tab shows whether your Proton versions can use it. Update GE-Proton with ProtonUp-Qt.

## Not Included on Purpose

These come up often but are **not** part of CryoUtilities, because the risk is too high or the benefit too small:

* **BIOS unlocking, undervolting, GPU/APU overclocking:** can cause crashes, data loss or a device that no longer
  boots. Not covered by warranty.
* **`mitigations=off`:** removes protection against CPU security vulnerabilities for a small gain.
* **Changing the NVMe I/O scheduler:** SteamOS already uses `none`, which is ideal for NVMe drives.

## Sources

Some wording and general sanity checks were provided by [Emin](https://github.com/xeome), who is likely to be a big
contributor going forward, given his interest in low-level Linux optimizations.

The rest is provided by [the Arch Wiki](https://wiki.archlinux.org), [Phoronix](https://www.phoronix.com),
[the sched_ext docs](https://docs.kernel.org/scheduler/sched-ext.html),
[kernel docs](https://docs.kernel.org) and various bits of knowledge that I've gathered over the years.
