package cli

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/fatih/color"
	"github.com/vlatan/ytmeta/internal/build"
	"github.com/vlatan/ytmeta/internal/config"
	"github.com/vlatan/ytmeta/internal/youtube"
)

const borderLen = 19

type Service struct {
	youtube *youtube.Service
}

func New(ctx context.Context) (*Service, error) {

	cfg, err := config.New()
	if err != nil {
		return nil, err
	}

	ytsvc, err := youtube.New(ctx, cfg.ApiKey)
	if err != nil {
		return nil, err
	}

	return &Service{ytsvc}, nil
}

func (s *Service) Run(ctx context.Context) error {

	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println(build.Version())
		return nil
	}

	args := flag.Args()
	if len(args) < 1 {
		return fmt.Errorf("usage: %s '<youtube-url>'", os.Args[0])
	}

	video, err := s.youtube.Video(ctx, args[0])
	if err != nil {
		return err
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 0, ' ', tabwriter.Debug)
	yellow := color.New(color.FgYellow, color.Bold)
	border := strings.Repeat("-", borderLen)
	border = fmt.Sprint(border, "\t", border)
	tab := yellow.Sprint("\t ")

	stats := []string{
		// fmt.Sprint("Title", tab, video.Snippet.Title),
		fmt.Sprint("Privacy Status", tab, video.PrivacyStatus),
		fmt.Sprint("Age Restricted", tab, video.AgeRestricted),
		fmt.Sprint("Embeddable", tab, video.Embeddable),
		fmt.Sprint("Region Restricted", tab, video.RegionRestricted),
		fmt.Sprint("Default Labguage", tab, video.DefaultLanguage),
		fmt.Sprint("Live Broadcast", tab, video.LiveBroadcast),
		fmt.Sprint("Duration", tab, video.Duration),
	}

	if _, err = yellow.Fprintln(w, border); err != nil {
		return err
	}

	for _, stat := range stats {
		if _, err = fmt.Fprintln(w, stat); err != nil {
			return err
		}
		if _, err = yellow.Fprintln(w, border); err != nil {
			return err
		}
	}

	return w.Flush()
}
