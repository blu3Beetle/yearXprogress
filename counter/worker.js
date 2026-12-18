// The visitor counter for the site. GitHub Pages can't keep a number, so this
// small Cloudflare Worker does: GET reads the count, POST adds one to it. The
// page posts once per browser (see docs/year.js). Only the total is stored.
const SITE = 'https://blu3beetle.github.io';

export default {
  async fetch(request, env) {
    const headers = {
      'Access-Control-Allow-Origin': '*',
      'Cache-Control': 'no-store',
    };
    if (request.method !== 'GET' && request.method !== 'POST') {
      return new Response('Method not allowed', { status: 405, headers });
    }

    let count = parseInt(await env.VISITOR_KV.get('count'), 10) || 0;
    if (request.method === 'POST' && request.headers.get('Origin') === SITE) {
      count += 1;
      await env.VISITOR_KV.put('count', String(count));
    }
    return Response.json({ count }, { headers });
  },
};
