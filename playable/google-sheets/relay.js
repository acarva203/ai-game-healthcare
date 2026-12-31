const { createHash } = require('node:crypto');

function config() {
  const { RESULTS_SCRIPT_URL: url, RESULTS_SCRIPT_SECRET: secret } = process.env;
  if (!url && !secret) return null;
  if (!url || url.trim() !== url || !/^https:\/\/script\.google\.com\/macros\/s\/[\w-]+\/exec$/.test(url) ||
      !secret || secret.trim() !== secret || !/^[\w-]{32,128}$/.test(secret)) {
    throw new Error('Set a Google Apps Script /exec URL and a 32–128 character URL-safe RESULTS_SCRIPT_SECRET.');
  }
  return { url, secret, destination: createHash('sha256').update(url).digest('hex') };
}

module.exports = async function results(req, res) {
  res.setHeader('Cache-Control', 'no-store');
  if (req.method !== 'POST') {
    res.setHeader('Allow', 'POST');
    return res.status(405).end();
  }
  try {
    const settings = config();
    if (!settings) return res.status(503).end();
    if (req.headers['x-results-destination'] !== settings.destination) return res.status(409).end();
    if (req.headers['content-type']?.split(';')[0].trim() !== 'application/json') {
      return res.status(415).end();
    }
    const summary = req.body;
    if (!summary || typeof summary !== 'object' || Array.isArray(summary) ||
        typeof summary.submission_id !== 'string' || Buffer.byteLength(JSON.stringify(summary)) > 4096) {
      return res.status(400).end();
    }

    const signal = AbortSignal.timeout(18_000);
    let response = await fetch(settings.url, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ secret: settings.secret, summary }),
      redirect: 'manual',
      signal,
    });
    // Apps Script Content Service serves the receipt from a one-time Google URL.
    if (response.status === 302 || response.status === 303) {
      const location = new URL(response.headers.get('location'));
      if (location.origin !== 'https://script.googleusercontent.com' || location.pathname !== '/macros/echo') {
        return res.status(502).end();
      }
      response = await fetch(location, { redirect: 'error', signal });
    }
    if (!response.ok) return res.status(502).end();
    const receipt = await response.json();
    if (receipt.error === 'invalid_summary') return res.status(400).end();
    if (receipt.submission_id !== summary.submission_id) return res.status(502).end();
    return res.status(200).json({ submission_id: receipt.submission_id });
  } catch {
    return res.status(502).end();
  }
};

if (require.main === module) {
  try {
    process.stdout.write(config()?.destination ?? '');
  } catch (error) {
    console.error(error.message);
    process.exitCode = 1;
  }
}
