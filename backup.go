package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/pkg/sftp"
)

func FindLatestBackup(sftpClient *sftp.Client, remotePath string) (string, error) {
	entries, err := sftpClient.ReadDir(remotePath)
	if err != nil {
		return "", fmt.Errorf("cannot list remote directory %s: %w", remotePath, err)
	}

	var backups []string
	for _, e := range entries {
		if e.IsDir() && strings.HasPrefix(e.Name(), "backup") && strings.HasSuffix(e.Name(), "-daily") {
			backups = append(backups, e.Name())
		}
	}

	if len(backups) == 0 {
		return "", fmt.Errorf("no backup directories found in %s", remotePath)
	}

	sort.Sort(sort.Reverse(sort.StringSlice(backups)))
	return backups[0], nil
}

func DownloadBackup(sftpClient *sftp.Client, remotePath, localPath, backupName string, files []string, log *Logger) error {
	localDir := filepath.Join(localPath, backupName)
	remoteDir := filepath.Join(remotePath, backupName)

	entries, err := sftpClient.ReadDir(remoteDir)
	if err != nil {
		return fmt.Errorf("cannot list remote backup %s: %w", remoteDir, err)
	}

	// Build allowed set if files filter is configured
	var allowed map[string]bool
	if len(files) > 0 {
		allowed = make(map[string]bool, len(files))
		for _, f := range files {
			allowed[f] = true
		}
	}

	if err := os.MkdirAll(localDir, 0755); err != nil {
		return fmt.Errorf("cannot create local directory %s: %w", localDir, err)
	}

	downloaded := 0
	skipped := 0
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if allowed != nil && !allowed[e.Name()] {
			continue
		}

		remoteFile := filepath.Join(remoteDir, e.Name())
		localFile := filepath.Join(localDir, e.Name())

		if local, err := os.Stat(localFile); err == nil && local.Size() == e.Size() {
			skipped++
			continue
		}

		log.Info("Downloading %s (%d bytes)", e.Name(), e.Size())
		if err := downloadFile(sftpClient, remoteFile, localFile); err != nil {
			return fmt.Errorf("cannot download %s: %w", e.Name(), err)
		}
		downloaded++
	}

	if downloaded == 0 {
		log.Info("Backup %s: all %d files already present, nothing to download", backupName, skipped)
	} else {
		log.Info("Backup %s: downloaded %d files, skipped %d", backupName, downloaded, skipped)
	}

	return nil
}

func downloadFile(sftpClient *sftp.Client, remotePath, localPath string) error {
	remote, err := sftpClient.Open(remotePath)
	if err != nil {
		return err
	}
	defer remote.Close()

	local, err := os.Create(localPath)
	if err != nil {
		return err
	}
	defer local.Close()

	_, err = io.Copy(local, remote)
	return err
}

func PurgeOldBackups(localPath string, keep int, log *Logger) error {
	entries, err := os.ReadDir(localPath)
	if err != nil {
		return fmt.Errorf("cannot list local directory %s: %w", localPath, err)
	}

	var backups []string
	for _, e := range entries {
		if e.IsDir() && strings.HasPrefix(e.Name(), "backup") && strings.HasSuffix(e.Name(), "-daily") {
			backups = append(backups, e.Name())
		}
	}

	if len(backups) <= keep {
		return nil
	}

	sort.Sort(sort.Reverse(sort.StringSlice(backups)))

	for _, name := range backups[keep:] {
		dir := filepath.Join(localPath, name)
		log.Info("Purging old backup: %s", name)
		if err := os.RemoveAll(dir); err != nil {
			log.Error("Failed to purge %s: %v", name, err)
		}
	}

	return nil
}
