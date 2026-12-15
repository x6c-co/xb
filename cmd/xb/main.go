package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	birdsocket "github.com/czerwonk/bird_socket"
	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

var (
	version = "alpha"
	commit  = ""
	date    = ""
)

const (
	bufferSize          = 10_000
	socketTimeout       = 30 * time.Second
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

	// socketTimeout bounds the connect and the query separately, so an
	// unresponsive BIRD cannot hang xb indefinitely.
	socket := birdsocket.NewSocket(socketPath,
		birdsocket.WithBufferSize(bufferSize),
		birdsocket.WithTimeout(socketTimeout),
	)

	_, err := socket.Connect()
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to connect to bird socket")
		os.Exit(1)
	}
	defer socket.Close()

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

	table := tablewriter.NewTable(os.Stdout,
		tablewriter.WithRenderer(renderer.NewBlueprint(tw.Rendition{
			Symbols: tw.NewSymbols(tw.StyleASCII),
			Borders: tw.Border{Left: tw.On, Top: tw.Off, Right: tw.On, Bottom: tw.Off},
		})),
		// Right-align the numeric columns (AS, Import, Export).
		tablewriter.WithRowAlignmentConfig(tw.CellAlignment{PerColumn: []tw.Align{
			tw.AlignLeft, tw.AlignLeft, tw.AlignLeft, tw.AlignLeft,
			tw.AlignRight, tw.AlignRight, tw.AlignRight,
		}}),
	)
	table.Header("Session", "State", "Since", "Neighbor", "AS", "Import", "Export")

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
				if err := table.Append(session, state, since, neighbor, as, im, ex); err != nil {
					fmt.Fprintln(os.Stderr, "failed to add table row:", err)
					os.Exit(1)
				}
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

	if err := table.Render(); err != nil {
		fmt.Fprintln(os.Stderr, "failed to render table:", err)
		os.Exit(1)
	}
}

func getElementAtIndex(slice []string, index int) string {
	if index < 0 || index >= len(slice) {
		return ""
	}
	return slice[index]
}
