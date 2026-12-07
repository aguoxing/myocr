package app

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo"

	"myocr/internal/i18n"
)

type updateState int

const (
	updIdle updateState = iota
	updChecking
	updCurrent
	updAvailable
	updDownloading
	updFailed
)

// applyUpdateSource points the updater at the feed in the settings, a
// mirror of the built-in GitHub feed, or back at the built-in one.
func (a *app) applyUpdateSource() {
	if base := strings.TrimSpace(a.settings.UpdateURL); base != "" {
		mygo.Updater.SetSource(httpFeed{base})
		return
	}
	mygo.Updater.SetSource(nil)
}

// httpFeed serves the manifests and files of an update mirror: an HTTPS
// directory holding what mygo build publishes.
type httpFeed struct{ base string }

func (f httpFeed) Manifest(ctx context.Context, prereleases bool) (io.ReadCloser, error) {
	base := strings.TrimRight(f.base, "/")
	return httpGet(ctx, fmt.Sprintf("%s/update-%s-%s.json", base, runtime.GOOS, runtime.GOARCH))
}

func (f httpFeed) Open(ctx context.Context, url string) (io.ReadCloser, error) {
	return httpGet(ctx, url)
}

func httpGet(ctx context.Context, url string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "mygo-updater")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	return resp.Body, nil
}

// checkUpdatesFromMenu opens the settings on the updates and checks there.
func (a *app) checkUpdatesFromMenu() {
	a.prefsTab.Set(prefsUpdates)
	a.openPrefs()
	a.checkUpdates(false)
}

// checkUpdates asks the update feed for a version newer than the running
// one. A silent check leaves the news to a toast in the main window; the
// settings show the outcome either way.
func (a *app) checkUpdates(silent bool) {
	switch a.updState.Peek() {
	case updChecking, updDownloading:
		return
	}
	if !mygo.Updater.Enabled() {
		a.updState.Set(updFailed)
		a.updErr.Set(i18n.T("Updates are not enabled in this build."))
		return
	}
	a.updState.Set(updChecking)
	a.updErr.Set("")
	a.upd = nil
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		up, err := mygo.Updater.Check(ctx)
		a.post(func() {
			switch {
			case err != nil:
				a.updState.Set(updFailed)
				a.updErr.Set(i18n.Tf("Could not check for updates: %s", err.Error()))
				if !silent {
					a.showToastIn(a.prefs, i18n.Tf("Could not check for updates: %s", err.Error()))
				}
			case up == nil:
				a.updState.Set(updCurrent)
				if !silent {
					a.showToastIn(a.prefs, i18n.T("You're on the latest version."))
				}
			default:
				a.upd = up
				a.updVersion.Set(up.Version)
				a.updNotes.Set(up.Notes)
				a.updState.Set(updAvailable)
				if silent {
					a.showToast(i18n.Tf("Version %s is available. Install it in Settings › Updates.", up.Version))
				}
			}
		})
	}()
}

// installUpdate downloads the update found and restarts into it.
func (a *app) installUpdate() {
	if a.upd == nil || a.updState.Peek() == updDownloading {
		return
	}
	up := a.upd
	a.updState.Set(updDownloading)
	a.updProgress.Set(-1)
	go func() {
		err := up.Install(context.Background(), func(downloaded, total int64) {
			if total <= 0 {
				return
			}
			p := float64(downloaded) / float64(total)
			a.post(func() { a.updProgress.Set(p) })
		})
		if err != nil {
			msg := i18n.Tf("Could not install the update: %s", err.Error())
			a.post(func() {
				a.updState.Set(updFailed)
				a.updErr.Set(msg)
				a.showToastIn(a.prefs, msg)
			})
			return
		}
		a.post(func() { mygo.App.Relaunch() })
	}()
}
