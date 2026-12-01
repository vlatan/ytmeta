package cli

import (
	"context"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/fatih/color"
	"github.com/vlatan/ytmeta/internal/config"
	"github.com/vlatan/ytmeta/internal/youtube"
)

const borderLen = 19

type Service struct {
	youtube *youtube.Service
	url     string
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

	if len(os.Args) != 2 {
		return nil, fmt.Errorf("usage: %s '<youtube-url>'", os.Args[0])
	}

	return &Service{ytsvc, os.Args[1]}, nil
}

func (s *Service) Run(ctx context.Context) error {

	video, err := s.youtube.Video(ctx, s.url)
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
