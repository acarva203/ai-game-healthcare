# Second Opinion

You’re the clinician on Monday’s outpatient shift. Nora needs to get back to her bakery. Eli worries he’ll miss the school bell. Both patients have a problem that matters outside the exam room.

You hear each patient first. Then you can reveal an AI suggestion, inspect its reasoning and decide what to say. **How much of the recommendation fits the person in front of you?**

## Play the two visits

1. Open [Second-Opinion.html](playable/dist/Second-Opinion.html) on GitHub and choose **Download raw file**. Open the downloaded file in a current browser. The artwork and Go game are bundled together.
2. Select **Nora’s file** on the desk. Choose **See patient**, then **Respond**. Selecting a line speaks it immediately.
3. Select **Read intake** to compare the chart with the conversation. **Show transcript** expands the full exchange. The transcript starts closed for each patient.
4. Select **View AI suggestions** when you’re ready. Open either **Why** explanation if you want it. Explain your diagnosis, read the patient’s reply, then explain your plan.
5. After Nora’s goodbye, select **Next file** to meet Eli. Once you close his visit, you can reread either conversation or start a new shift.

| Monday | Patient | What to listen for |
|---|---|---|
| 8:15 a.m. | Nora, a baker | Two plasters have slipped off since breakfast. Her daughter is handling the morning rush alone. |
| 2:20 p.m. | Eli, a school caretaker | He reported a faulty bell. The engineer says it works. |

The game runs offline without an account or API key. The patients and AI suggestions are scripted. This is a fictional learning exercise. The optional clinical references open external websites.

## Controls and progress

- Click or tap a response, or press its number. **Tab** moves focus and **Enter** or **Space** selects a focused control.
- **Pause** or **Escape** opens reading preferences during a visit. You can enlarge text or reduce motion. On the appointment slip, **Escape** puts the file back.
- When **Saved in this tab** appears, you can reload the same tab and continue. If the browser blocks storage, keep the tab open. Starting over clears both visits after confirmation.

## Build from source

The game uses Go 1.24 or newer and the standard library. From the repository root, run the following commands.

```sh
cd playable
go test ./...
go run .
```

Open `playable/dist/Second-Opinion.html`. To run a local preview, use `go run . -serve 8620` from `playable/` and visit [the local game](http://127.0.0.1:8620/).

The [developer guide](playable/README.md) covers the WebAssembly build, tests and artwork credits. The current demo ends after Eli. The remaining appointments and independent performance review are planned for a later build.

<details>
<summary>Case scripts and test coverage · contains spoilers</summary>

The [Nora script](planning/patients/01-nora.md) and [Eli script](planning/patients/02-eli.md) list the possible exchanges. The Go tests cover 16 routes through Nora’s visit and 12 through Eli’s, including all 192 combined paths. They check that each visit retains only the chosen replies and that a saved shift can resume between appointments.

</details>

<details>
<summary>Earlier hospital oversight prototype</summary>

The original Python simulation is still available. Run `python3 -m hospital_game` with Python 3.11 or later. The [original game specification](docs/01-game-spec.md) and [examples](examples/README.md) describe that separate prototype.

</details>
