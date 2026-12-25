package domain

import "time"

// Process is a process running on the node.
type Process struct {
	PID        int32    `json:"pid"`
	Command    string   `json:"command"`
	Args       string   `json:"args"`
	State      string   `json:"state"`
	Threads    int32    `json:"threads"`
	Memory     uint64   `json:"memory"`
	CPU        *float64 `json:"cpu"` // percentage of a single core
	CPUSeconds float64  `json:"cpuSeconds"`
}

// Link is a network interface.
type Link struct {
	Name      string   `json:"name"`
	Kind      string   `json:"kind"`
	Physical  bool     `json:"physical"`
	Up        bool     `json:"up"`
	MAC       string   `json:"mac"`
	MTU       uint32   `json:"mtu"`
	Addresses []string `json:"addresses"`
}

type Route struct {
	Destination string `json:"destination"`
	Gateway     string `json:"gateway"`
	Link        string `json:"link"`
	Priority    uint32 `json:"priority"`
}

// Connection is a connection or a listening port in the node's own network.
type Connection struct {
	Protocol string `json:"protocol"`
	Local    string `json:"local"`
	Remote   string `json:"remote"`
	State    string `json:"state"`
	Listen   bool   `json:"listen"`
	Process  string `json:"process"`
}

type Network struct {
	Links       []Link       `json:"links"`
	Routes      []Route      `json:"routes"`
	Connections []Connection `json:"connections"`
}

// File is an entry in the file system of the node.
type File struct {
	Name     string    `json:"name"`
	Dir      bool      `json:"dir"`
	Link     string    `json:"link"`
	Size     int64     `json:"size"`
	Mode     string    `json:"mode"`
	Modified time.Time `json:"modified"`
}

// FileView is the content of a path: the entries of a directory or the text of a file.
type FileView struct {
	Path    string `json:"path"`
	Dir     bool   `json:"dir"`
	Entries []File `json:"entries"`
	Content string `json:"content"`
	Binary  bool   `json:"binary"`
	// Truncated indicates that only the beginning of the file was read.
	Truncated bool `json:"truncated"`
}
