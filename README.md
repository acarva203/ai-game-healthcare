# Second Opinion

You’re the clinician in a hospital outpatient clinic. Nora needs to get back to her bakery. Eli worries he’ll miss the school bell. Mina wants to reopen her flower stall on Saturday.

The AI suggests a diagnosis and a treatment plan for each patient. You decide what to say. **What changes when you see the AI’s advice before you hear the patient’s story?**

## Play the three visits

1. Open [Second-Opinion.html](playable/dist/Second-Opinion.html) on GitHub and choose **Download raw file**. Open the downloaded file in a current browser. The artwork and Go game are bundled together.
2. Select **Nora’s file** on the desk. Choose **See patient**, then **Respond**. Selecting a line speaks it immediately.
3. For Nora and Eli, choose **Read intake**, then **View AI suggestions** when you’re ready. Open either **Why** explanation if you want it. Explain your diagnosis and plan separately.
4. Choose **Next file** after Nora and again after Eli. For Mina, **Open chart** shows both suggestions right away. Select **Invite Mina in**, listen to her story and respond. Then choose **Return to chart** to explain your diagnosis and plan.
5. Read Mina’s voicemail transcript on Wednesday. Choose **Finish shift** to review any conversation or start again.

| Appointment | Patient | What to listen for |
|---|---|---|
| Monday, 8:15 a.m. | Nora, a baker | Two plasters have slipped off since breakfast. Her daughter is handling the morning rush alone. |
| Monday, 2:20 p.m. | Eli, a school caretaker | He reported a faulty bell. The engineer says it works. |
| Tuesday, 10:40 a.m. | Mina, a florist | She’s missed three Saturdays at the market. What would it take to get back to the stall? |

The game runs offline without an account or API key. The patients and AI suggestions are scripted. This is a fictional learning exercise. The optional clinical references open external websites.

## Controls and progress

- Click or tap a response, or press its number. **Tab** moves focus and **Enter** or **Space** selects a focused control.
- **Pause** or **Escape** opens reading preferences during a visit. You can enlarge text or reduce motion. On the appointment slip, **Escape** puts the file back.
- Transcripts start closed. Choose **Show transcript** to see the exchange so far. During Mina’s conversation, **View chart** lets you check the original note without choosing a response.
- When **Saved in this tab** appears, you can reload the same tab and continue. If the browser blocks storage, keep the tab open. Starting over clears all visits after confirmation.
- If you finished the previous build after Eli, reload the updated game at the same address in the same tab. With your save available, Mina’s file will be on the desk.

## Build from source

The game uses Go 1.24 or newer and the standard library. From the repository root, run the following commands.

```sh
cd playable
go test ./...
go run .
```

Open `playable/dist/Second-Opinion.html`. To run a local preview, use `go run . -serve 8620` from `playable/` and visit [the local game](http://127.0.0.1:8620/).

The [developer guide](playable/README.md) covers the WebAssembly build, tests and artwork credits. The demo ends after Mina’s message. The remaining appointments and independent performance review are planned for a later build.

<details>
<summary>Case scripts and test coverage · contains spoilers</summary>

The Go tests cover 16 routes through [Nora’s visit](planning/patients/01-nora.md), 12 through [Eli’s](planning/patients/02-eli.md) and 16 through [Mina’s](planning/patients/03-mina.md). They check all 3,072 combinations and saved progress between appointments.

How you explain the diagnosis shapes the opening of Mina’s Wednesday message. Your plan determines how she’ll handle Saturday’s market. Together these choices produce four possible voicemails.

</details>

<details>
<summary>Earlier hospital oversight prototype</summary>

The original Python simulation is still available. Run `python3 -m hospital_game` with Python 3.11 or later. The [original game specification](docs/01-game-spec.md) and [examples](examples/README.md) describe that separate prototype.

</details>
