package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	birdsocket "github.com/czerwonk/bird_socket"
	"github.com/olekukonko/tablewriter"
)

var (
	version = "alpha"
	commit  = ""
	date    = ""
)

const (
	bufferSize          = 10_000
	showProtocolsAllCMD = "show protocols all"
	newEntryKey         = "1002-"
	neighborASKey       = "Neighbor AS:"
	neighborAddressKey  = "Neighbor address:"
	importUpdatesKey    = "Import updates:"
	exportUpdatesKey    = "Export updates:"
	bgp                 = "BGP"
	birdSocketKey       = "BIRD_SOCKET"
)

func main() {
	socketPath := "/var/run/bird/bird.ctl"
	if v := os.Getenv(birdSocketKey); v != "" {
		socketPath = v
	}

	var debug bool
	var showVersion bool
	flag.StringVar(&socketPath, "socket", socketPath, "path to socket")
	flag.BoolVar(&debug, "debug", debug, "output more data")
	flag.BoolVar(&showVersion, "version", showVersion, "shows the version")
	flag.Parse()

	if showVersion {
		fmt.Printf("%s (%s) [%s]\n", version, commit, date)
		os.Exit(0)
	}

	// Note: bird_socket has no timeout option; if BIRD is unresponsive this will hang.
	socket := birdsocket.NewSocket(socketPath, birdsocket.WithBufferSize(bufferSize))

	_, err := socket.Connect()
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to connect to bird socket")
		os.Exit(1)
	}

	reply, err := socket.Query(showProtocolsAllCMD)
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to query BIRD")
		os.Exit(1)
	}

	protocols := string(reply)

	if debug {
		fmt.Println(protocols)
	}

	lines := strings.Split(protocols, "\n")

	isBGP := false

	header := []string{"Session", "State", "Since", "Neighbor", "AS", "Import", "Export"}
	borders := tablewriter.Border{Left: true, Top: false, Right: true, Bottom: false}

	table := tablewriter.NewWriter(os.Stdout)
	table.SetBorders(borders)
	table.SetHeader(header)

	session := ""
	state := ""
	neighbor := ""
	as := ""
	im := ""
	ex := ""
	since := ""

	for _, line := range lines {
		if strings.HasPrefix(line, newEntryKey) {
			line = strings.ReplaceAll(line, newEntryKey, "")
			fields := strings.Fields(line)
			if len(fields) < 2 || fields[1] != bgp {
				continue
			}
			isBGP = true
			session = fields[0]

			state = getElementAtIndex(fields, 3)
			since = getElementAtIndex(fields, 4) + " " + getElementAtIndex(fields, 5)
		}

		if strings.Contains(line, neighborASKey) && isBGP {
			neighborASFields := strings.Fields(line)
			as = getElementAtIndex(neighborASFields, 2)
		}

		if strings.Contains(line, neighborAddressKey) && isBGP {
			neighborAddressFields := strings.Fields(line)
			neighbor = getElementAtIndex(neighborAddressFields, 2)
		}

		if strings.Contains(line, importUpdatesKey) && isBGP {
			importUpdateFields := strings.Fields(line)
			im = getElementAtIndex(importUpdateFields, 6)
		}

		if strings.Contains(line, exportUpdatesKey) && isBGP {
			exportUpdateFields := strings.Fields(line)
			ex = getElementAtIndex(exportUpdateFields, 6)
		}

		if len(line) <= 1 {
			isBGP = false

			if session != "" {
				table.Append([]string{session, state, since, neighbor, as, im, ex})
			}

			session = ""
			state = ""
			neighbor = ""
			as = ""
			im = ""
			ex = ""
			since = ""
		}
	}

	table.Render()
}

func getElementAtIndex(slice []string, index int) string {
	if index < 0 || index >= len(slice) {
		return ""
	}
	return slice[index]
}
