# Second Opinion · Monday’s shift

Download [the standalone version](dist/Second-Opinion.html) and open it in a browser. The file contains the artwork, dialogue and game logic. Both visits run offline. The optional NHS and NICE reference links open websites.

## Play

Start with Nora’s 8:15 a.m. appointment. After her goodbye, **Next file** returns you to reception for Eli’s 2:20 p.m. visit. Both patients speak before the AI appears. The suggestions and explanations are scripted for these fictional consultations.

- Use a mouse, touch, or **Tab** and **Enter**. Press **1**, **2** or **3** to speak a numbered line. **Escape** puts the file back before the consultation.
- In the room or chart, choose **Pause** or press **Escape**. You can adjust text size or reduce motion. **Resume visit** returns to the same decision. You can also press **Escape** to resume.
- **Show transcript** and **Hide transcript** change the view without choosing a response. Intake starts with the latest exchange if the transcript is closed. Each new visit starts collapsed. Once the AI appears, use the **Patient info**, **Transcript** and **Reference** tabs to compare the evidence.
- First explain the diagnosis. Read the patient’s reaction before explaining the plan. Each choice is final. Eli’s booking card reflects your choice. **Read transcripts** opens the two conversations separately after you close his visit.
- **Saved in this tab** means you can reload the same tab. If the browser blocks saving, keep the tab open and use **Try saving again**. If a record is unreadable, **Try again** leaves it intact. Starting over requires confirmation.

Each visit records spoken choices, the conversation heard so far and the active chart tab and explanations at each decision. The game sends no play data to a service.

## Build and test in Go

Use [Go](https://go.dev/dl/) 1.24 or newer. The game, tests and packager use Go’s standard library. From the repository root, the following commands use a project-local compiler if available or fall back to Go on your PATH.

```sh
cd playable
export PATH="$PWD/.tools/go/bin:$PATH"
go test ./...
go run .
```

Open [dist/Second-Opinion.html](dist/Second-Opinion.html) in a current browser with WebAssembly and gzip decompression support. To preview the same build on a local server, run `go run . -serve 8620` from `playable/`, open [the local game](http://127.0.0.1:8620/) and press **Ctrl+C** in the terminal when finished.

[main.go](main.go) compiles the game for WebAssembly and embeds it with the matching Go runtime, CSS and artwork. The only JavaScript is Go’s browser runtime and the short loader that starts it. The build also creates a local `runtime.js` so you can open [index.html](index.html) and reload it after CSS or artwork edits. Run `go run .` again after changing Go, dialogue or templates, and before sharing a new standalone version.

The tests cover 192 combined paths through [Nora](../planning/patients/01-nora.md) and [Eli](../planning/patients/02-eli.md). They check both bookings, the difference between hearing Eli’s hours and reading them in his chart, transcript visibility and save replay. For static checks run `go vet ./...` and `GOOS=js GOARCH=wasm go vet ./cmd/browser` from this directory.

With Node.js installed, you can also test storage failures, retries and recovery under Go’s WebAssembly runner. These tests use an isolated store.

```sh
GOOS=js GOARCH=wasm go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./cmd/browser
```

## Source and artwork

| To change… | Edit |
|---|---|
| Patient dialogue, intake, suggested diagnosis, treatment and references | [Nora](game/nora.json) and [Eli](game/eli.json), embedded by [game/patient.go](game/patient.go) |
| Branches and individual decisions | [game/visit.go](game/visit.go) |
| Appointment order, completed visits and replay | [game/shift.go](game/shift.go) |
| Screen layouts and control labels | [Go templates](internal/view/screens.gohtml), [view helpers](internal/view/view.go) and [game.css](game.css) |
| Keyboard and pointer input, focus and chart navigation | [cmd/browser/main_js.go](cmd/browser/main_js.go) |
| Pause, reading preferences and restart confirmation | [cmd/browser/panel_js.go](cmd/browser/panel_js.go) |
| Session storage, reading position and recovery | [cmd/browser/session_js.go](cmd/browser/session_js.go) |

The game can resume a Nora-only save in the same tab. If you already finished Nora’s visit in the earlier build, the next file belongs to Eli.

### Artwork and credits

The [reception desk](assets/desk.jpg) comes from the original Second Opinion Figma storyboard. The [exam room](assets/exam-room.png) is an AI-assisted adaptation of the consultation illustration with its original character removed.

The two fictional patients use temporary [Pexels stock photographs](https://www.pexels.com/license/). The models are unrelated to the cases.

- [Nora](assets/nora.jpg) uses [Mikhail Nilov’s photograph](https://www.pexels.com/photo/an-elderly-woman-in-white-shirt-wearing-an-eyeglasses-8307331/).
- [Eli](assets/eli.jpg) uses [a photograph by Apunto Group Agencia de publicidad](https://www.pexels.com/photo/man-sitting-at-white-table-against-wall-7752803/).

The browser clips each portrait in [index.html](index.html) and positions it in [game.css](game.css). When final artwork is ready, replace the image, adjust its outline and check the positioning on both desktop and mobile. Update the artwork list in [main_test.go](main_test.go) if filenames change, then test and rebuild.
