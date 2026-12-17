package gui

import (
	"net/http"
	"sync"

	"github.com/cgartlab/SwiftInstall/internal/update"
)

// updateApplyMu serialises self-upgrades: two concurrent applies would race for
// the same backup name and the same executable, and the loser could restore an
// already-replaced program on top of the winner's.
var updateApplyMu sync.Mutex

// updateAppliedVersion records the release this process already swapped in.
// The running process keeps reporting its old build version until it restarts,
// so without this a second apply request (a double click, a page retry) would
// download and replace the same build all over again.
//
// Guarded by updateApplyMu.
var updateAppliedVersion string

// updateOptions builds the self-update options for one request. The version
// comes from update.CurrentVersion, which the CLI records at startup; the proxy
// is the session's, so an upgrade uses what the rest of the GUI uses.
//
// A package-level var so tests can point the check at a local fake release
// server instead of api.github.com.
var updateOptions = func(s *server) update.Options {
	return update.Options{Proxy: s.opts.Proxy}
}

// registerUpdateRoutes wires the two self-update endpoints. It is called from
// (*server).routes; keeping it in its own file means this feature can be added
// or removed without touching the rest of the API.
func registerUpdateRoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("/api/update-check", s.handleUpdateCheck)
	mux.HandleFunc("/api/update/apply", s.handleUpdateApply)
}

// handleUpdateCheck reports whether a newer SwiftInstall release exists.
//
//	GET /api/update-check → {current, latest, hasUpdate, notes, assets:[{name,url,size}]}
//
// A failed check is 502 with a readable error. The page must never render a
// network failure as "已是最新版本": those are different facts, and only one of
// them means there is nothing to do.
func (s *server) handleUpdateCheck(w http.ResponseWriter, r *http.Request) {
	if !requireGET(w, r) {
		return
	}
	res, err := update.Check(r.Context(), updateOptions(s))
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// handleUpdateApply downloads, verifies and swaps in the latest release.
//
//	POST /api/update/apply
//	  → 200 {ok:true, applied:true, previous, latest, target, restartRequired, message}
//	  → 200 {ok:true, applied:false, current, latest, message}   already latest
//	  → 409 {ok:false, error}   running build is not comparable (a local build)
//	  → 502 {ok:false, error}   check/download/checksum/swap failed, with reason
//
// The release is checked again here rather than trusting the browser: the page
// may have been open for a while, and installing an asset list fetched minutes
// ago is how a stale asset URL or a superseded build gets installed.
//
// Like the GUI's other POST endpoints this trusts the loopback binding; when the
// window's button is wired it is worth adding an Origin check, since replacing
// the program is harder to undo than saving a preset.
func (s *server) handleUpdateApply(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}

	updateApplyMu.Lock()
	defer updateApplyMu.Unlock()

	opts := updateOptions(s)
	res, err := update.Check(r.Context(), opts)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	if !res.Comparable {
		reason := res.Warning
		if reason == "" {
			reason = "当前版本不是发布版本，无法判断是否有更新"
		}
		writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": reason})
		return
	}
	if res.HasUpdate && updateAppliedVersion == res.Latest {
		// Already swapped in by this process; the old version number is only
		// still visible because the program has not been restarted.
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":              true,
			"applied":         true,
			"alreadyApplied":  true,
			"previous":        res.Current,
			"latest":          res.Latest,
			"restartRequired": true,
			"message":         "已经升级到 " + res.Latest + s.restartHint(),
		})
		return
	}
	if !res.HasUpdate {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":      true,
			"applied": false,
			"current": res.Current,
			"latest":  res.Latest,
			"message": "已是最新版本（" + res.Current + "），无需升级",
		})
		return
	}

	report, err := update.Apply(r.Context(), opts, res)
	if err != nil {
		// The readable reason matters more than the status code here: the
		// window shows it verbatim.
		writeJSON(w, http.StatusBadGateway, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	updateAppliedVersion = report.Latest
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":              true,
		"applied":         true,
		"previous":        report.Previous,
		"latest":          report.Latest,
		"target":          report.Target,
		"restartRequired": report.RestartRequired,
		"message":         "已下载并校验通过，程序已替换为 " + report.Latest + s.restartHint(),
	})
}

// restartHint 说清楚「怎么让新版本生效」。
//
// 桌面窗口关掉只是收进托盘（desktop.closeToTray），进程还在跑旧版本。
// 一句「关闭并重新打开」在这里是错的：用户照做，然后以为升级没生效。
func (s *server) restartHint() string {
	if s.opts.Embedded {
		return "。下一步：右键点托盘图标选「退出」，再重新打开 SwiftInstall——直接关窗口只是收进托盘。"
	}
	return "。下一步：关掉这个页面，重新运行 sis web 或重新打开 SwiftInstall。"
}
