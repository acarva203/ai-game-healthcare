# Google Sheets results

The hosted game can record one row for each completed shift whose player chooses **Share and play**. The spreadsheet can stay private. Apps Script writes as the spreadsheet owner, and Vercel keeps the shared secret server-side.

## Set up collection

1. Create a Google spreadsheet for the playtest. Copy the spreadsheet ID from between `/d/` and `/edit` in its URL.
2. From that spreadsheet, open **Extensions → Apps Script** and replace the contents of `Code.gs` with [the results script](Code.gs). In **Project Settings → Script properties**, set `RESULTS_SPREADSHEET_ID` to the ID from step 1 and `RESULTS_SCRIPT_SECRET` to a fresh, randomly generated secret. Use 32–128 letters, digits, underscores or hyphens. Running `openssl rand -hex 32` generates one.
3. Choose **Deploy → New deployment → Web app**. Set **Execute as** to **Me** and **Who has access** to **Anyone**, then authorize the script and copy its `https://script.google.com/macros/s/…/exec` URL. This setting allows the server to call the web app. The script requires the shared secret before writing, and spreadsheet access is managed separately. [Google Apps Script web app setup](https://developers.google.com/apps-script/guides/web)
4. In Vercel, set `RESULTS_SCRIPT_URL` to the web app URL and `RESULTS_SCRIPT_SECRET` to the same secret, then redeploy. Set both variables for the deployment environment you want to use. A separate spreadsheet and Apps Script deployment can receive preview data. For a different collection spreadsheet, use a new Apps Script deployment URL so old in-progress consent cannot carry across destinations.
5. Open the deployed game in a fresh tab, choose **Share and play** and complete a shift. Look for **Anonymous results shared** in the game and one row on the automatically created **Results** tab. A second shift played without sharing should leave the row count unchanged.

The standalone download and deployments without either setting play locally. A deployment with only one setting fails the build. The old Supabase setup is available for [historical exports and queries](../../supabase/README.md).

## Read the results

The first columns are `submission_id`, `consent_version`, `outcome` and `habit`. The remaining columns are prefixed with the fictional case IDs `nora`, `eli`, `mina`, `dev` and `luis`. Filter `outcome` or use it as a pivot table row field to count each ending.

- Response numbers are one-based. Zero means a branch did not appear. Each response has a matching `_seconds` column, capped at 600 and including pauses.
- Counts such as `why_diagnosis`, `why_plan` and `reference` record openings before the case's final response and cap at 99.
- The submission ID is random and specific to one shift. A manual retry reuses it. Keep the ID column and headers intact so Apps Script can detect a previously recorded row.
- The sheet receives no names, contact details, transcripts, precise timestamps or persistent player IDs. The public game endpoint records voluntary submissions and cannot verify that they came from distinct players.
