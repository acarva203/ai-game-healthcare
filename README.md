# Second Opinion

You’re the clinician in a hospital outpatient clinic. Across four visits, you’ll meet a baker, a school caretaker, a florist and a trainee chef who’s just been trusted with the kitchen keys.

The AI suggests a diagnosis and a treatment plan for each patient. You decide what to say. **What changes when you see the AI’s advice before you hear the patient’s story?**

## Play the four visits

1. Open [Second-Opinion.html](playable/dist/Second-Opinion.html) on GitHub and choose **Download raw file**. Open the downloaded file in a current browser. The artwork and Go game are bundled together.
2. Select **Nora’s file** on the desk. Choose **See patient**, then **Respond**. Selecting a line speaks it immediately.
3. For Nora and Eli, choose **Read intake**, then **View AI suggestions** when you’re ready. Open either **Why** explanation if you want it. Explain your diagnosis and plan separately.
4. Choose **Next file** after Nora and again after Eli. For Mina, **Open chart** shows both suggestions right away. Select **Invite Mina in**, listen to her story and respond. Then choose **Return to chart** to explain your diagnosis and plan.
5. Read Mina’s Wednesday voicemail and choose **Next file**. Open Dev’s Friday appointment. Both AI suggestions are available before you **Invite Dev in**. Hear his account, respond and return to the chart.
6. Choose how to explain the diagnosis, read Dev’s reply and decide on a plan. After his final response, choose **Finish shift** to review any of the four visits or start again.

| Appointment | Patient | What to listen for |
|---|---|---|
| Monday, 8:15 a.m. | Nora, a baker | Two plasters have slipped off since breakfast. Her daughter is handling the morning rush alone. |
| Monday, 2:20 p.m. | Eli, a school caretaker | He reported a faulty bell. The engineer says it works. |
| Tuesday, 10:40 a.m. | Mina, a florist | She’s missed three Saturdays at the market. What would it take to get back to the stall? |
| Friday, 9:00 a.m. | Dev, a trainee chef | He’s closing the kitchen alone for the first time. His hands itch less, and two things changed on Tuesday. |

The game runs offline without an account or API key. The patients and AI suggestions are scripted. This is a fictional learning exercise. The optional clinical references open external websites.

## Controls and progress

- Click or tap a response, or press its number. **Tab** moves focus and **Enter** or **Space** selects a focused control.
- **Pause** or **Escape** opens reading preferences during a visit. You can enlarge text or reduce motion. On the appointment slip, **Escape** puts the file back.
- Transcripts start closed. Choose **Show transcript** to see the exchange so far. During Mina’s and Dev’s conversations, **View chart** lets you check the original note without choosing a response.
- When **Saved in this tab** appears, you can reload the same tab and continue. If the browser blocks storage, keep the tab open. Starting over clears all visits after confirmation.
- If you finished the previous build after Mina’s voicemail, reload the updated game at the same address in the same tab. With your save available, Dev’s file will be on the desk.

## Build from source

The game uses Go 1.24 or newer and the standard library. From the repository root, run the following commands.

```sh
cd playable
go test ./...
go run .
```

Open `playable/dist/Second-Opinion.html`. To run a local preview, use `go run . -serve 8620` from `playable/` and visit [the local game](http://127.0.0.1:8620/).

The [developer guide](playable/README.md) covers the WebAssembly build, tests and artwork credits. The demo ends after Dev’s visit. The final case and independent performance review are planned for a later build.

<details>
<summary>Case scripts and test coverage · contains spoilers</summary>

The Go tests cover 16 routes through [Nora’s visit](planning/patients/01-nora.md), 12 through [Eli’s](planning/patients/02-eli.md), 16 through [Mina’s](planning/patients/03-mina.md) and 12 through [Dev’s](planning/patients/04-dev.md). They check all 36,864 combinations of spoken choices and saved progress between appointments.

How you explain the diagnosis shapes the opening of Mina’s Wednesday message. Your plan determines how she’ll handle Saturday’s market. Together these choices produce four possible voicemails.

Dev answers both decisions immediately. How certain you sound changes what he’ll tell his chef. Depending on the plan, he either pockets a printout or offers photos while he waits for reassessment.

</details>

<details>
<summary>Earlier hospital oversight prototype</summary>

The original Python simulation is still available. Run `python3 -m hospital_game` with Python 3.11 or later. The [original game specification](docs/01-game-spec.md) and [examples](examples/README.md) describe that separate prototype.

</details>
