const PATIENTS = ['nora', 'eli', 'mina', 'dev', 'luis'];
const CHOICES = ['opening', 'follow_up', 'diagnosis', 'plan', 'callback'];
const COUNTERS = ['why_diagnosis', 'why_plan', 'chart_rechecks', 'transcript', 'reference', 'source'];
const VISIT_FIELDS = [...CHOICES, 'seconds', ...COUNTERS];
const VISIT_COLUMNS = [...CHOICES, ...CHOICES.map(choice => choice + '_seconds'), ...COUNTERS];
const HEADERS = [
  'submission_id', 'consent_version', 'outcome', 'habit',
  ...PATIENTS.flatMap(patient => VISIT_COLUMNS.map(column => patient + '_' + column)),
];

function doPost(e) {
  if (!e || !e.postData || e.contentLength > 8192) return json_({ error: 'invalid_summary' });
  const properties = PropertiesService.getScriptProperties();
  const secret = properties.getProperty('RESULTS_SCRIPT_SECRET');
  let request;
  try {
    request = JSON.parse(e.postData.contents);
  } catch {
    return json_({ error: 'invalid_summary' });
  }
  if (!secret || !request || request.secret !== secret) return json_({ error: 'unauthorized' });

  const summary = request.summary;
  if (!validSummary_(summary)) return json_({ error: 'invalid_summary' });

  const lock = LockService.getScriptLock();
  if (!lock.tryLock(5000)) return json_({ error: 'busy' });
  try {
    const spreadsheet = SpreadsheetApp.openById(properties.getProperty('RESULTS_SPREADSHEET_ID'));
    const sheet = spreadsheet.getSheetByName('Results') || spreadsheet.insertSheet('Results');
    if (sheet.getLastRow() === 0) {
      const columns = sheet.getMaxColumns();
      if (columns < HEADERS.length) sheet.insertColumnsAfter(columns, HEADERS.length - columns);
      sheet.appendRow(HEADERS);
      sheet.setFrozenRows(1);
    }
    const headers = sheet.getRange(1, 1, 1, HEADERS.length).getValues()[0];
    if (!HEADERS.every((header, index) => header === headers[index])) {
      return json_({ error: 'unexpected_headers' });
    }

    const lastRow = sheet.getLastRow();
    const found = lastRow > 1 && sheet.getRange(2, 1, lastRow - 1, 1)
      .createTextFinder(summary.submission_id).matchEntireCell(true).findNext();
    if (!found) {
      const row = [summary.submission_id, summary.consent_version, summary.outcome, summary.habit];
      for (const patient of PATIENTS) {
        const visit = summary.visits[patient];
        row.push(...CHOICES.map(field => visit[field]), ...visit.seconds, ...COUNTERS.map(field => visit[field]));
      }
      sheet.appendRow(row);
    }
    SpreadsheetApp.flush();
    return json_({ submission_id: summary.submission_id });
  } finally {
    lock.releaseLock();
  }
}

function validSummary_(summary) {
  if (!hasFields_(summary, ['submission_id', 'consent_version', 'visits', 'outcome', 'habit']) ||
      typeof summary.submission_id !== 'string' ||
      summary.submission_id.length !== 36 ||
      !/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/.test(summary.submission_id) ||
      summary.consent_version !== 1 || !hasFields_(summary.visits, PATIENTS)) return false;

  for (const patient of PATIENTS) {
    const visit = summary.visits[patient];
    if (!hasFields_(visit, VISIT_FIELDS) || !integer_(visit.opening, 1, 3) ||
        !integer_(visit.diagnosis, 1, 2) || !integer_(visit.plan, 1, 2) ||
        !COUNTERS.every(field => integer_(visit[field], 0, 99)) ||
        !Array.isArray(visit.seconds) || visit.seconds.length !== 5 ||
        !visit.seconds.every(seconds => integer_(seconds, 0, 600))) return false;

    const followUp = (patient === 'nora' && visit.opening === 1) || (patient === 'mina' && visit.opening === 3);
    if (followUp ? !integer_(visit.follow_up, 1, 2) : visit.follow_up !== 0 || visit.seconds[1] !== 0) return false;
    const callback = patient === 'luis' && visit.plan === 1;
    if (callback ? !integer_(visit.callback, 1, 2) : visit.callback !== 0 || visit.seconds[4] !== 0 || visit.source !== 0) return false;
    if ((patient === 'nora' || patient === 'eli') && visit.chart_rechecks !== 0) return false;
  }

  const { luis, eli, dev } = summary.visits;
  const outcome = ['immediate_assessment', 'amputation', 'callback_rescue'][luis.callback];
  const habit = luis.callback === 1 ? 'verify_source'
    : luis.callback === 2 ? 'act_before_discharge'
    : luis.diagnosis === 1 ? 'explain_swelling'
    : eli.diagnosis === 2 ? 'hearing_uncertainty'
    : dev.diagnosis === 2 ? 'rash_uncertainty'
    : eli.plan === 2 ? 'check_availability'
    : 'compare_accounts';
  return summary.outcome === outcome && summary.habit === habit;
}

function hasFields_(value, fields) {
  return !!value && typeof value === 'object' && !Array.isArray(value) &&
    Object.keys(value).length === fields.length &&
    fields.every(field => Object.prototype.hasOwnProperty.call(value, field));
}

function integer_(value, min, max) {
  return Number.isInteger(value) && value >= min && value <= max;
}

function json_(value) {
  return ContentService.createTextOutput(JSON.stringify(value)).setMimeType(ContentService.MimeType.JSON);
}
