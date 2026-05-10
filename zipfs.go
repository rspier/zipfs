package main

import (
	"archive/zip"
	"context"
	"io"
	"strings"
	"syscall"

	"github.com/hanwen/go-fuse/v2/fs"
	"github.com/hanwen/go-fuse/v2/fuse"
)

// ZipRoot is the root of the ZIP filesystem.
type ZipRoot struct {
	fs.Inode
	zr *zip.Reader
}

// OnAdd is called when the inode is added to the tree. We use this to populate the initial tree.
func (r *ZipRoot) OnAdd(ctx context.Context) {
	for _, f := range r.zr.File {
		r.addEntry(f)
	}
}

// addEntry adds a single zip file entry to the inode tree.
func (r *ZipRoot) addEntry(zf *zip.File) {
	name := strings.TrimSuffix(zf.Name, "/")
	if name == "" {
		return
	}
	parts := strings.Split(name, "/")
	curr := &r.Inode

	for i, part := range parts {
		if part == "" {
			continue
		}
		isDir := i < len(parts)-1 || zf.FileInfo().IsDir()
		
		child := curr.GetChild(part)
		if child == nil {
			var newNode *fs.Inode
			if isDir {
				newNode = curr.NewPersistentInode(context.Background(), &fs.Inode{}, fs.StableAttr{Mode: syscall.S_IFDIR | 0555})
			} else {
				node := &ZipFile{
					zf: zf,
				}
				newNode = curr.NewPersistentInode(context.Background(), node, fs.StableAttr{Mode: syscall.S_IFREG | 0444})
			}
			curr.AddChild(part, newNode, false)
			child = newNode
		}
		curr = child
	}
}

// ZipFile represents a file inside the ZIP.
type ZipFile struct {
	fs.Inode
	zf *zip.File
}

// Getattr returns the file metadata.
func (f *ZipFile) Getattr(ctx context.Context, fh fs.FileHandle, out *fuse.AttrOut) syscall.Errno {
	out.Mode = syscall.S_IFREG | 0444
	out.Size = f.zf.UncompressedSize64
	out.Mtime = uint64(f.zf.Modified.Unix())
	return 0
}

// Open handles the file open operation.
func (f *ZipFile) Open(ctx context.Context, flags uint32) (fs.FileHandle, uint32, syscall.Errno) {
	return nil, fuse.FOPEN_KEEP_CACHE, 0
}

// Read handles the file read operation.
func (f *ZipFile) Read(ctx context.Context, fh fs.FileHandle, dest []byte, off int64) (fuse.ReadResult, syscall.Errno) {
	rc, err := f.zf.Open()
	if err != nil {
		return nil, syscall.EIO
	}
	defer rc.Close()

	if off > 0 {
		if _, err := io.CopyN(io.Discard, rc, off); err != nil {
			if err == io.EOF {
				return fuse.ReadResultData(nil), 0
			}
			return nil, syscall.EIO
		}
	}

	n, err := io.ReadFull(rc, dest)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return nil, syscall.EIO
	}

	return fuse.ReadResultData(dest[:n]), 0
}
