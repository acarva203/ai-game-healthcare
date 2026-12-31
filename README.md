# Second Opinion

You’re the clinician in a hospital outpatient clinic. It’s Monday morning. Nora has already gone through two plasters and wants to get back to the bakery before the rush is over.

The AI suggests a diagnosis and a treatment plan for each patient. You decide what to say. **What changes when you see the AI’s advice before you hear the patient’s story?**

[Play online](https://second-opinion-alpha.vercel.app/) or [read the complete game script](planning/Second-Opinion-Complete-Script.docx). The script contains spoilers for every ending.

## Play the game

1. [Play Second Opinion online](https://second-opinion-alpha.vercel.app/) or download [Second-Opinion.html](playable/dist/Second-Opinion.html) using **Download raw file**. Open the downloaded file in a current browser. The artwork and Go game are bundled together.
2. Choose **Play without sharing** or **Share and play**. Then select **Nora’s file** on the desk. Choose **See patient**, then **Respond**. Selecting a line speaks it immediately.
3. For Nora and Eli, choose **Read intake**, then **View AI suggestions** when you’re ready. Open either **Why** explanation if you want it. Explain your diagnosis and plan separately.
4. Choose **Next file** after Nora and again after Eli. For Mina, **Open chart** shows both suggestions right away. Select **Invite Mina in**, listen to her story and respond. Then choose **Return to chart** to explain your diagnosis and plan.
5. Read Mina’s Wednesday voicemail and choose **Next file**. On Friday, see Dev first, then choose **Next file** for Luis. Both charts show the AI’s suggestions before you invite the patient in. Hear each patient’s reply to your diagnosis before choosing a plan.
6. After Luis’s appointment, choose **Continue**. If a call comes in, you can check the note’s source before answering. Read the hospital update and see Luis at follow-up. After his final line, choose **Close chart** and then **Read your review**.

| Appointment | Patient | What to listen for |
|---|---|---|
| Monday, 8:15 a.m. | Nora, a baker | Two plasters have slipped off since breakfast. Her daughter is handling the morning rush alone. |
| Monday, 2:20 p.m. | Eli, a school caretaker | He reported a faulty bell. The engineer says it works. |
| Tuesday, 10:40 a.m. | Mina, a florist | She’s missed three Saturdays at the market. What would it take to get back to the stall? |
| Friday, 9:00 a.m. | Dev, a trainee chef | He’s closing the kitchen alone for the first time. His hands itch less, and two things changed on Tuesday. |
| Friday, 9:15 a.m. | Luis, a community centre volunteer | He usually puts the chairs out on Fridays. Today someone brought a chair to him. |

The game runs offline without an account or API key. The patients and AI suggestions are scripted. This is a fictional learning exercise. The optional clinical references open external websites.

## Complete game script

Open the [31-page Word document](planning/Second-Opinion-Complete-Script.docx) on GitHub and select **Download raw file**. Use the linked scene index to jump to a patient, follow one branch or compare outcomes.

| Pages | What’s included |
|---|---|
| 1–2 | Scene index, consent and controls |
| 3–12 | Nora, Eli, Mina and Dev, including all four versions of Mina’s voicemail |
| 13–17 | Luis’s consultation, callback, three hospital outcomes and follow-up |
| 18–25 | Independent review findings and all seven closing recommendations |
| 26–31 | A worked review, the choices that produced it, and end-of-shift controls |

The document captures the dialogue in [the published build](https://github.com/acarva203/ai-game-healthcare/tree/49f41141003dcaa8ddeef87a560bd9dfdaf5bb5e/playable). To change the game, edit the [patient scripts and review logic](playable/game/) and [rebuild the playable file](#build-from-source).

See the [archive](ARCHIVE.md) for earlier patient drafts, paper playtests, sample reviews and the original hospital oversight simulation.

## Optional results sharing

Both choices give you all five visits and the same independent review. **Play without sharing** keeps your play data in the tab. If you opt in, you can still choose **Pause → Turn off sharing for this shift** before closing the last chart. Starting a new session asks again. Older saves stay local.

When sharing is configured, **Close chart** for Luis sends one anonymous summary to the game team’s Google Sheet if the player opted in. It contains response numbers, elapsed decision times, counts of evidence and AI explanation checks, the outcome and the review topic. A random code prevents duplicate submissions for that shift. The game sends no names, contact details, transcripts, precise timestamps or persistent player IDs. Hosting providers may keep technical logs such as IP addresses.

Sharing needs a connection. If the receipt is missing, continue to your review or choose **Retry sharing**. Clearing the tab won’t remove a result already sent. See the [Google Sheets guide](playable/google-sheets/README.md) for setup and result columns.

## Independent performance review

Your two-page review draws on the words you chose in all five consultations. It gives separate feedback on diagnosis and care, without a score or grade.

- **Two decisions on Friday** compares your plans for Dev and Luis. The first page then covers Nora, Eli, Mina and Dev. Expand **Your words** under any name to see exactly how you explained the diagnosis and plan.
- **Luis’s timeline** places the morning AI summary beside Luis’s account. It includes the phone conversation only if it happened, then the hospital outcome you saw and one habit to practise.

Choose **Earlier visits** to return to the first page or **Finish review** to close the document. You can reread it and open each transcript until you confirm a new session.

## Controls and progress

- Click or tap a response, or press its number. **Tab** moves focus and **Enter** or **Space** selects a focused control.
- **Pause** or **Escape** opens reading preferences during a visit. You can enlarge text or reduce motion. On the appointment slip, **Escape** puts the file back.
- Transcripts start closed. Choose **Show transcript** to see the exchange so far. During Mina’s, Dev’s and Luis’s conversations, **View chart** lets you check the original note without choosing a response.
- When **Saved in this tab** appears, you can reload the same tab and continue. If the browser blocks storage, keep the tab open. Starting over clears all visits after confirmation.
- If you already finished Luis’s visit in the previous build, reload the updated file at the same address in the same tab. With the save available, you can go straight to **Read your review**.

## Build from source

The game uses Go 1.24 or newer and the standard library. From the repository root, run the following commands.

```sh
cd playable
go test ./...
go run .
```

Open `playable/dist/Second-Opinion.html`. To run a local preview, use `go run . -serve 8620` from `playable/` and visit [the local game](http://127.0.0.1:8620/).

The [developer guide](playable/README.md) covers the WebAssembly build, [Vercel deployment](playable/README.md#deploy-on-vercel), review logic, tests and artwork credits.

<details>
<summary>Case scripts and test coverage · contains spoilers</summary>

The Go tests cover 16 routes through [Nora’s visit](playable/game/nora.json), 12 through [Eli’s](playable/game/eli.json), 16 through [Mina’s](playable/game/mina.json), 12 through [Dev’s](playable/game/dev.json) and 18 through [Luis’s](playable/game/luis.json). They check the review for each of the 663,552 combinations of spoken choices and test saved progress between appointments.

How you explain the diagnosis shapes the opening of Mina’s Wednesday message. Your plan determines how she’ll handle Saturday’s market. Together these choices produce four possible voicemails.

Dev answers both decisions immediately. How certain you sound changes what he’ll tell his chef. Depending on the plan, he either pockets a printout or offers photos while he waits for reassessment.

Luis gets the same first treatment response as Dev. His 9:10 a.m. AI summary says he walks normally and has no swelling. Both fields are empty on the intake form. His first conversation with you shapes what he recalls several weeks later. Either diagnosis leaves both plans available.

| Morning plan | 3:40 p.m. call | What happens in this story |
|---|---|---|
| Arrange assessment here | No call | The team corrects the note and treats Luis. He keeps his leg and needs help getting around. |
| Send Luis home | Arrange emergency help | Luis returns by ambulance. He keeps his leg after urgent treatment and needs ongoing care. |
| Send Luis home | Rely on the morning note and book tomorrow’s clinic | A friend calls for help overnight. The infection spreads despite treatment. Luis has a left below-knee amputation. |

Only the two missed chances together lead to the third ending. Reading the source or opening the AI’s reasoning never changes the outcome by itself. The timeline and outcomes are fictional and need clinical review.

</details>

<details>
<summary>Archived hospital oversight prototype</summary>

The original Python simulation is still available. Run `python3 -m hospital_game` with Python 3.11 or later. The [original game specification](docs/01-game-spec.md) and [examples](examples/README.md) describe that separate prototype.

</details>
