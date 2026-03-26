package main

import (
	"fmt"
	"os"
)

func main() {
	cfg, err := LoadConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Config error: %v\n", err)
		os.Exit(1)
	}

	log, err := NewLogger(cfg.LocalPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Logger error: %v\n", err)
		os.Exit(1)
	}
	defer log.Close()

	log.Info("Starting go-backup")

	if !ShouldPull(cfg.LocalPath, cfg.Interval) {
		log.Info("Last pull was less than %d days ago, skipping", cfg.Interval)
		return
	}

	log.Info("Connecting to %s@%s:%d", cfg.User, cfg.Host, cfg.Port)

	sshClient, err := NewSSHClient(cfg)
	if err != nil {
		log.Error("SSH connection failed: %v", err)
		os.Exit(1)
	}
	defer sshClient.Close()
	log.Info("SSH connection established")

	sftpClient, err := NewSFTPClient(sshClient)
	if err != nil {
		log.Error("SFTP session failed: %v", err)
		os.Exit(1)
	}
	defer sftpClient.Close()
	log.Info("SFTP session established")

	latest, err := FindLatestBackup(sftpClient, cfg.RemotePath)
	if err != nil {
		log.Error("Failed to find latest backup: %v", err)
		os.Exit(1)
	}
	log.Info("Latest backup: %s", latest)

	if err := DownloadBackup(sftpClient, cfg.RemotePath, cfg.LocalPath, latest, cfg.Files, log); err != nil {
		log.Error("Download failed: %v", err)
		os.Exit(1)
	}
	log.Info("Download complete")

	if err := MarkPulled(cfg.LocalPath); err != nil {
		log.Error("Failed to save pull state: %v", err)
	}

	if err := PurgeOldBackups(cfg.LocalPath, cfg.Keep, log); err != nil {
		log.Error("Purge failed: %v", err)
	}

	log.Info("go-backup finished")
}
