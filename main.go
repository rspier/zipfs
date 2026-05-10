package main

import (
	"archive/zip"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/hanwen/go-fuse/v2/fs"
	"github.com/hanwen/go-fuse/v2/fuse"
)

func main() {
	debug := flag.Bool("debug", false, "print debug data")
	flag.Parse()
	if flag.NArg() < 2 {
		fmt.Printf("Usage:\n  %s [options] ZIP-FILE MOUNT-POINT\n", os.Args[0])
		os.Exit(2)
	}

	zipPath := flag.Arg(0)
	mountPoint := flag.Arg(1)

	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		log.Fatal(err)
	}
	// We keep the reader open for the duration of the mount.
	defer reader.Close()

	root := &ZipRoot{
		zr: &reader.Reader,
	}

	opts := &fs.Options{
		MountOptions: fuse.MountOptions{
			Debug:  *debug,
			FsName: "zipfs",
			Name:   "zipfs",
		},
	}
	
	// The tree will be populated in root.OnAdd when the filesystem is mounted.

	server, err := fs.Mount(mountPoint, root, opts)
	if err != nil {
		log.Fatalf("Mount fail: %v\n", err)
	}
	log.Printf("Mounted %s on %s", zipPath, mountPoint)

	// Handle signals for clean unmount.
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-c
		log.Printf("Received signal, unmounting...")
		err := server.Unmount()
		if err != nil {
			log.Printf("Unmount failed: %v", err)
		}
	}()

	server.Wait()
	log.Printf("Exiting.")
}
