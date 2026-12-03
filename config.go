package main

import "time"

const (
	proxyListURL    = "https://raw.githubusercontent.com/SoliSpirit/mtproto/master/all_proxies.txt"
	inputFileName   = "all_proxies.txt"
	outputFileName  = "working_proxies.txt"
	dataDir         = ""
	defaultDirName  = "Downloads"
	downloadTimeout = 60 * time.Second

	tcpWorkers = 128
	tcpTimeout = 3 * time.Second

	mtprotoWorkers  = 64
	mtprotoTimeout  = 10 * time.Second
	mtprotoAttempts = 1

	deepWorkers      = 96
	deepRounds       = 3
	deepRoundTimeout = 20 * time.Second
	deepRoundPause   = 2 * time.Second
	deepPings        = 3
	deepPingInterval = 500 * time.Millisecond
	deepNumberOfDC   = 5

	packageName  = "mtproxy-checker"
	repoSlug     = "KamishiroIyamoto/" + packageName
	releasesPage = "https://github.com/" + repoSlug + "/releases"
	releasesAPI  = "https://api.github.com/repos/" + repoSlug + "/releases/latest"
)
