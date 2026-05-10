# ZipFS - ZIP FUSE Filesystem

ZipFS is a high-performance, read-only FUSE filesystem written in Go that allows you to mount ZIP archives as local directories. It is designed with compatibility and efficiency in mind, specifically supporting 32-bit platforms and legacy environments.

## Background

ZipFS is a partial replacement for archivemount. We were using archivemount on a
resource constrained system. It was using too much CPU, and would lock up when
the system was under heavy memory pressure. We needed a more lightweight,
efficient, and reliable solution.

Thus was born zipfs.

It does one thing, and has no bells and whistles. In our deployment, it has a
constant memory usage and sips CPU.

## Features

- **Read-Only Access**: Securely browse and read files inside ZIP archives.
- **High Performance**: Caches the entire ZIP directory structure at startup for near-instantaneous `ls` and `find` operations.
- **32-Bit Support**: Fully compatible with 386 architectures and legacy kernels (tested on 3.2+).
- **Efficient Decompression**: Decompresses files on-the-fly during read operations without needing large amounts of memory.
- **Background Mode**: Automatically daemonizes once the mount succeeds, ensuring the command returns only when the filesystem is ready.

## Prerequisites

- **Go**: 1.21 or later (standard kernels) or legacy Go (older kernels).
- **FUSE**: `fuse` package must be installed on your system.
- **FUSE Permissions**: The user running the mount must have permissions to access `/dev/fuse`.

## Installation

### From Source

1. Clone the repository:

   ```bash
   git clone https://github.com/user/zipfuse.git
   cd zipfuse
   ```

2. Build the binary:

   ```bash
   make build
   ```

3. (Optional) Build for 32-bit systems:
   ```bash
   make build32
   ```

## Usage

To mount a ZIP file:

```bash
./zipfs [options] <ZIP-FILE> <MOUNT-POINT>
```

### Options

- `-debug`: Enable debug logging for FUSE operations.
- `-fg`: Stay in the foreground. By default, `zipfs` will daemonize once the mount is successful.

### Example

```bash
mkdir -p ~/mnt/my_zip
./zipfs my_archive.zip ~/mnt/my_zip
```

To unmount:

```bash
fusermount -u ~/mnt/my_zip
```

## Development

### Running Tests

```bash
make test
```

### Cleaning Up

```bash
make clean
```

## License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.
