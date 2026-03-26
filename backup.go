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

func DownloadBackup(sftpClient *sftp.Client, remotePath, localPath, backupName string, log *Logger) error {
	localDir := filepath.Join(localPath, backupName)

	if info, err := os.Stat(localDir); err == nil && info.IsDir() {
		log.Info("Backup %s already exists locally, skipping", backupName)
		return nil
	}

	remoteDir := filepath.Join(remotePath, backupName)
	entries, err := sftpClient.ReadDir(remoteDir)
	if err != nil {
		return fmt.Errorf("cannot list remote backup %s: %w", remoteDir, err)
	}

	if err := os.MkdirAll(localDir, 0755); err != nil {
		return fmt.Errorf("cannot create local directory %s: %w", localDir, err)
	}

	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		remotePath := filepath.Join(remoteDir, e.Name())
		localFile := filepath.Join(localDir, e.Name())

		log.Info("Downloading %s (%d bytes)", e.Name(), e.Size())
		if err := downloadFile(sftpClient, remotePath, localFile); err != nil {
			return fmt.Errorf("cannot download %s: %w", e.Name(), err)
		}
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
