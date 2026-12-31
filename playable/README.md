# Second Opinion · Playable shift

Download [the standalone version](dist/Second-Opinion.html) and open it in a browser. The file contains the artwork, dialogue and game logic. All five visits run offline. The optional NHS and NICE reference links open websites.

For a read-through, download the [complete Word script](../planning/Second-Opinion-Complete-Script.docx). It covers all five visits, the outcomes and the independent review. The [archive](../ARCHIVE.md) lists the earlier drafts.

## Play

Choose **Start**, then **Play without sharing** or **Share and play**. On the desk, select **Read** to open the patient intake. Use **Continue** on the main menu to return to a shift saved in this tab. On Monday, meet Nora at 8:15 a.m. and Eli at 2:20 p.m. Both patients speak before the AI appears. After Eli receives his booking card, **Next file** brings you to Tuesday’s appointment with Mina. The suggestions and explanations are scripted for these fictional consultations.

- Use a mouse, touch, or **Tab** and **Enter**. Press **1**, **2** or **3** to speak a numbered line. **Escape** puts the file back before the consultation.
- In the room or chart, choose **Pause** or press **Escape**. You can adjust text size or reduce motion. **Resume visit** returns to the same decision. You can also press **Escape** to resume.
- **Show transcript** and **Hide transcript** change the view without choosing a response. Each visit starts collapsed. When deciding on a diagnosis or plan, use the **Patient info**, **Transcript** and **Reference** tabs to compare the evidence.
- For Mina, Dev and Luis, **Open chart** shows both AI suggestions before the consultation. You can expand each explanation independently. In the room, **View chart** lets you check the note without losing your place. Choose **Return to chart** after the conversation to explain the diagnosis and plan separately.
- Mina’s reactions arrive together in Wednesday’s voicemail transcript. Choose **Next file** to open Friday’s 9:00 a.m. appointment. Dev’s AI note uses Monday’s chart and Friday’s intake. Compare those entries with his account of the kitchen clean-down.
- After Dev’s reply to the plan, choose **Next file** for Luis Alvarez at 9:15 a.m. Read his chart, invite him in, and choose how to respond. After he replies to your plan, choose **Continue**.
- If Luis calls, compare what he says at 3:40 p.m. with the 9:10 a.m. summary. **Check the source of the note** expands in place. The morning transcript, intake and suggestions are also available. Only a spoken response answers the call.
- Read the hospital update and choose **Continue to follow-up**. Hear Luis’s final words, then choose **Close chart** and **Read your review**.
- **Saved in this tab** means you can reload the same tab. If the browser blocks saving, keep the tab open and use **Try saving again**. If a record is unreadable, **Try again** leaves it intact. Starting over requires confirmation.

Each visit keeps spoken choices, the conversation heard so far and the active chart tab and explanations in the local save. On a hosted deployment with sharing configured, **Share and play** enables a single [anonymous summary](google-sheets/README.md) when Luis’s chart closes. Choose **Pause → Turn off sharing for this shift** any time before that. On a failed upload you can still read the review and retry manually. Older saves always stay local.

## Independent performance review

The report runs locally in Go. [Review logic](game/review.go) matches each recorded decision to the finding written for that response in the patient’s JSON file. It uses the decision type to account for Nora’s and Mina’s optional extra exchanges. Timing, chart tabs and opened explanations never determine a finding.

1. **Two decisions on Friday** selects one of four comparisons of Dev’s and Luis’s plans. Nora, Eli, Mina and Dev each get a separate account of what came up in conversation, the diagnosis and the care decision. Expand **Your words** for the two selected lines or **Read transcripts** for the complete conversations.
2. **Luis’s timeline** compares the 9:10 a.m. summary with the 9:15 a.m. visit. Only a recorded phone response adds the 3:40 p.m. call. The hospital findings come later. The final habit draws on the call, Luis’s assessment, the certainty of an explanation or the fit of Eli’s booking, in that order.

**Earlier visits** returns to page one. **Finish review** leaves the review and the five collapsed transcripts available until a confirmed restart. Mina’s record includes her voicemail. Luis’s includes his hospital update, follow-up and any call. Reading the report never changes a patient’s record.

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

The tests cover 663,552 combined paths through [Nora](game/nora.json), [Eli](game/eli.json), [Mina](game/mina.json), [Dev](game/dev.json) and [Luis](game/luis.json). They check both bookings, the timing of the AI suggestions, all four voicemail versions, transcript visibility and save replay. Luis’s 18 paths combine three openings, two diagnoses and three outcomes. Run `go test ./game -run TestLuisDecisionBoundaries` to check the callback, source controls, hospital updates and reloads independently. For static checks run `go vet ./...` and `GOOS=js GOARCH=wasm go vet ./cmd/browser` from this directory.

Every combined path builds a [review](game/review_test.go) and checks its findings against the completed visits. For a quick check of the Friday comparison, final habit, page navigation and saved reports, run `go test ./game -run 'TestReviewFindings|TestCompletedShift'`.

With Node.js installed, you can also test storage failures, retries and recovery under Go’s WebAssembly runner. These tests use an isolated store.

```sh
GOOS=js GOARCH=wasm go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./cmd/browser
```

## Deploy on Vercel

Use the repository root or `playable/` as the project root. The corresponding [root configuration](../vercel.json) or [game configuration](vercel.json) sets the framework to **Other** and runs [publish.sh](publish.sh). It copies the checked-in standalone game to `public/index.html`. Run `go run .` from `playable/` and commit the rebuilt HTML whenever the game changes. The build tool in `main.go` must run during development. Deploying it as a Go server can fail at request time because it expects a local compiler.

From the repository root, run `sh playable/publish.sh` to reproduce the static output. To enable collection on a hosted deployment, follow the [Google Sheets setup](google-sheets/README.md) and set `RESULTS_SCRIPT_URL` and `RESULTS_SCRIPT_SECRET` in Vercel. The browser submits to `/api/results` on the game’s own site. Only a destination identifier goes into the HTML.

Check the branch preview at `/` before promoting it. A preview promotion leaves Git history unchanged. Keep the configuration and rebuilt HTML in the production branch for future automatic deploys.

## Source and artwork

| To change… | Edit |
|---|---|
| Patient dialogue, intake, suggested diagnosis, treatment and references | [Nora](game/nora.json), [Eli](game/eli.json), [Mina](game/mina.json), [Dev](game/dev.json) and [Luis](game/luis.json), embedded by [game/patient.go](game/patient.go) |
| Branches and individual decisions | [game/visit.go](game/visit.go) |
| Appointment order, completed visits and replay | [game/shift.go](game/shift.go) |
| Independent review, Friday comparison and final habit | [game/review.go](game/review.go) and [review template](internal/view/review.gohtml) |
| Screen layouts and control labels | [Go templates](internal/view/screens.gohtml), [view helpers](internal/view/view.go) and [game.css](game.css) |
| Keyboard and pointer input, focus and chart navigation | [cmd/browser/main_js.go](cmd/browser/main_js.go) |
| Pause, reading preferences and restart confirmation | [cmd/browser/panel_js.go](cmd/browser/panel_js.go) |
| Session storage, reading position and recovery | [cmd/browser/session_js.go](cmd/browser/session_js.go) |
| Consent, withdrawal, status and retries | [cmd/browser/sharing_js.go](cmd/browser/sharing_js.go) |
| Shared summary and upload | [game/results.go](game/results.go), [internal/results/results.go](internal/results/results.go) and [Google Sheets integration](google-sheets/) |

The game can resume earlier saves in the same tab at the same address. If you finished an earlier build after Nora, Eli, Mina or Dev, the next patient’s file will be waiting on the desk. An earlier save that ended after Luis opens at **Read your review**. A reload during the review restores the current page, reading position and expanded quotes when storage is available.

### Artwork and credits

The [main menu](assets/landing.png) and [reception desk](assets/desk.png) use the supplied Second Opinion artwork. The [exam room](assets/exam-room.png) is an AI-assisted adaptation of the consultation illustration with its original character removed.

The fictional patients use temporary [Pexels stock photographs](https://www.pexels.com/license/). The models are unrelated to the cases.

- [Nora](assets/nora.jpg) uses [Mikhail Nilov’s photograph](https://www.pexels.com/photo/an-elderly-woman-in-white-shirt-wearing-an-eyeglasses-8307331/).
- [Eli](assets/eli.jpg) uses [a photograph by Apunto Group Agencia de publicidad](https://www.pexels.com/photo/man-sitting-at-white-table-against-wall-7752803/).
- [Mina](assets/mina.jpg) uses [a photograph by Ivan S](https://www.pexels.com/photo/a-woman-sitting-on-the-chair-8499266/). Her chair and taped walking stick are separate illustrations in the scene.
- [Dev](assets/dev.jpg) uses [a photograph by thirugraphy .11](https://www.pexels.com/photo/young-man-sitting-on-a-chair-17164780/).
- [Luis](assets/luis.jpg) uses [a photograph by Sohail Bakhshi](https://www.pexels.com/photo/elderly-man-wearing-plaid-long-sleeves-14011979/).

The browser clips each portrait in [index.html](index.html) and positions it in [game.css](game.css). When final artwork is ready, replace the image, adjust its outline and check the positioning on both desktop and mobile. Update the artwork list in [main_test.go](main_test.go) if filenames change, then test and rebuild.
