- **A node prunes its unused images daily, when `prune` is set.** `k3s crictl rmi --prune` runs from
  a systemd timer that catches up after a missed boot, and removes the images no container uses. The
  kubelet's image GC is a percentage of the image filesystem, which on a shared array either never runs
  or churns; this removes exactly the unused images. It is off by default, because a node whose next pod
  would have to pull its image again is a node that should keep them.
