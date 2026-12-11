// wesktop - web and desktop UI toolkit built on the Fyne toolkit.
// Copyright (c) 2026 Carlo Seghi (https://github.com/acs48)
// SPDX-License-Identifier: MIT
// Project: https://github.com/acs48/wesktop
// Licensed under the MIT License; see the LICENSE file for details.

package main

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"github.com/acs48/wesktop"
)

// LogLevel is a custom int-based type for dropdown selection
type LogLevel int

const (
	LogLevelDebug LogLevel = iota
	LogLevelInfo
	LogLevelWarn
	LogLevelError
)

// ServerConfig demonstrates the new compact formgen tag syntax
type ServerConfig struct {
	// String fields with various options
	BaseURL string `formgen:"desc=[Base URL];default=[http://example.com:8080];isrequired"`
	APIKey  string `formgen:"desc=[API Key];password;isrequired"`
	Notes   string `formgen:"desc=[Notes];default=[It's working, tested with a=1,b=2]"`

	// Integer fields with validation
	Port    int `formgen:"desc=[Port];default=[8080];min=[1];max=[65535];onchange=[OnPortChange]"`
	MaxConn int `formgen:"desc=[Max Connections];default=[100];min=[1];max=[1000]"`

	// Float fields
	TimeoutSec float64 `formgen:"desc=[Timeout (seconds)];default=[30.5];min=[0.1];max=[300]"`
	Threshold  float32 `formgen:"desc=[Threshold];default=[0.75];min=[0];max=[1]"`

	// Boolean as checkbox
	DisableLog  bool `formgen:"desc=[Logging];label=[disable];radio"`
	EnableLog   bool `formgen:"desc=[Logging];label=[enable];radio"`
	EnableCache bool `formgen:"desc=[Cache];label=[enable]"`

	// Time fields
	StartTime   time.Time     `formgen:"desc=[Start Time];default=[now]"`
	MaxDuration time.Duration `formgen:"desc=[Max Duration];default=[1h30m]"`

	// String slice (multi-line)
	AllowedHosts []string `formgen:"desc=[Allowed Hosts (one per line)];default=[example.com|||api.example.org|||localhost]"`

	// Custom int-based type for dropdown
	LogLevel LogLevel `formgen:"desc=[Log Level];options=[Debug|||Info|||Warn|||Error]"`

	// Radio group example
	DayOfWeek int `formgen:"desc=[Day];radio=[Schedule];default=[1]"`
}

// Callback function for onchange handler
func (s *ServerConfig) OnPortChange(port int, err error) {
	if err == nil {
		fmt.Printf("Port changed to: %d\n", port)
	} else {
		fmt.Printf("Port change error: %v\n", err)
	}
}

func main() {
	myApp := app.New()
	myWindow := myApp.NewWindow("FormGen Example")

	// Create config with some default values
	config := ServerConfig{
		BaseURL:     "http://example.com:8080",
		Port:        8080,
		APIKey:      "changeme",
		EnableLog:   true,
		EnableCache: false,
		TimeoutSec:  30.0,
		MaxConn:     100,
		LogLevel:    LogLevelInfo,
		DayOfWeek:   1,
	}

	// Create form dialog using the new compact tag syntax
	fgu := wesktop.NewFormGenDialog(
		[]any{&config},
		"Server Configuration",
		"Save",
		"Cancel",
		func(confirmed bool) {
			if confirmed {
				fmt.Println("=== Form Submitted ===")
				fmt.Printf("BaseURL: %s\n", config.BaseURL)
				fmt.Printf("Port: %d\n", config.Port)
				fmt.Printf("APIKey: %s\n", config.APIKey)
				fmt.Printf("EnableLog: %v\n", config.EnableLog)
				fmt.Printf("EnableCache: %v\n", config.EnableCache)
				fmt.Printf("TimeoutSec: %f\n", config.TimeoutSec)
				fmt.Printf("MaxConn: %d\n", config.MaxConn)
				fmt.Printf("LogLevel: %d\n", config.LogLevel)
				fmt.Printf("DayOfWeek: %d\n", config.DayOfWeek)
				fmt.Printf("StartTime: %v\n", config.StartTime)
				fmt.Printf("MaxDuration: %v\n", config.MaxDuration)
				fmt.Printf("AllowedHosts: %v\n", config.AllowedHosts)
				fmt.Printf("Notes: %s\n", config.Notes)
			} else {
				fmt.Println("Form cancelled")
			}
		},
		myWindow,
		fyne.NewSize(500, 400),
	)

	// Show the scrollable dialog (title, confirm, dismiss are now taken from constructor)
	fgu.ShowScrollableDialog(wesktop.KeepStruct)

	myWindow.Resize(fyne.NewSize(600, 600))
	myWindow.Show()
	myApp.Run()
}
