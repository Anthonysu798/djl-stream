# NVIDIA GPU encoding in a Proxmox container

> This is a user-contributed guide, written by hefftv for a Debian 13 container (LXC) on Proxmox VE 9.1.1. It is not actively maintained.

Install DJL Stream in the container as described in the [README](../README.md#run-it) and check that a two minute test stream works before you start on the GPU.

## Set up the driver

1. Make sure IOMMU is enabled on the Proxmox host and that the GPU is attached to the container.
2. In the container, install `gcc`, `ffmpeg`, `make` and CUDA, in that order. [NVIDIA's guide](https://developer.nvidia.com/blog/nvidia-ffmpeg-transcoding-guide/) covers the dependencies. You may need Debian's `non-free` repositories.
3. Update the host and the container, and restart both.
4. Download the driver for your GPU from [NVIDIA](https://www.nvidia.com/en-us/drivers/). It has to be the same version as the one on the host. Don't install it with `apt`, which can pick a version that doesn't match.
5. Make the file executable with `chmod +x NVIDIA-*.run` and run it. If it reports errors, [this guide](https://github.com/gma1n/LXC-JellyFin-GPU) may help.
6. Run `nvidia-smi` in the container. It should list your GPU and show the same driver version as the host.

## Use it

Under **Configure, Video** in the admin, choose the NVIDIA codec. Only codecs that your ffmpeg supports are listed. Then test a stream from more than one device.

## Common problems

- **CUDA errors in the log.** The CUDA drivers are missing or incomplete. See the [installation guide](https://docs.nvidia.com/cuda/cuda-installation-guide-linux).
- **`nvidia-smi` cannot communicate with the driver.** Either the versions on the host and in the container differ, or more than one version is installed. Remove all NVIDIA drivers from the container and install the matching one.
