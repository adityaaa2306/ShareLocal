import { put, list } from '@vercel/blob';
import { randomUUID, timingSafeEqual } from 'node:crypto';

const events = new Set([
  'view','new','daily','copy-install','copy-run','copy-review','demo','github','downloads',
  'brew','launch','first','active','ready','review','firstLink','check'
]);

// No client IDs, arbitrary parameters, URLs or request contents in storage.
export default async function handler(req,res) {
  res.setHeader('Cache-Control','private, no-store');
  if (process.env.VERCEL_ENV !== 'production') return res.status(404).end();
  if (req.method === 'POST') {
    const event = req.query.event;
    if (!events.has(event) || (req.headers.origin && req.headers.origin !== 'https://sharelocal-xi.vercel.app'))
      return res.status(400).end();
    const day = new Date().toISOString().slice(0,10);
    await put(`counts/${day}/${event}/${randomUUID()}`, '1', {access:'private'});
    return res.status(204).end();
  }
  const key = process.env.METRICS_KEY;
  const expected = Buffer.from('Bearer '+key);
  const supplied = Buffer.from(req.headers.authorization || '');
  if (!key || expected.length !== supplied.length || !timingSafeEqual(expected,supplied))
    return res.status(401).end();
  const days = {};
  let cursor;
  do {
    const batch = await list({prefix:'counts/',limit:1000,cursor});
    for (const {pathname} of batch.blobs) {
      const [,day,event] = pathname.split('/');
      if (!events.has(event)) continue;
      const row = days[day] ??= {};
      row[event] = (row[event] || 0)+1;
    }
    cursor = batch.cursor;
  } while (cursor);
  res.json(days);
}
