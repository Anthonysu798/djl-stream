// A private stream: who gets in, how, and that nothing else is a way around.
const http = require('node:http');
const WebSocket = require('ws');
var request = require('supertest');
request = request('http://127.0.0.1:8080');

const { loadRoutes } = require('./lib/openapi');
const { defaultAdminPassword, getAdminResponse, sendAdminPayload } = require('./lib/admin');

const PASSWORD = 'a family password';
const BROWSER = 'Mozilla/5.0 (X11; Linux x86_64)';
const PAGE = { 'User-Agent': BROWSER, Accept: 'text/html,*/*;q=0.8' };

// Checking a password is slow by design, more so on a busy machine.
jest.setTimeout(60000);

const setPrivate = async (value) =>
	(await sendAdminPayload('config/privatestream', { value })).body
		.privateStream;

const signIn = (body, headers = {}) =>
	request.post('/api/access').set(headers).send(body);

const cookiesOf = (res) =>
	(res.headers['set-cookie'] || []).map((cookie) => cookie.split(';')[0]);

const signedIn = async (body = { password: PASSWORD }) => {
	const res = await signIn(body);
	expect(res.status).toBe(200);
	return cookiesOf(res);
};

const settingsOf = async () =>
	(await getAdminResponse('serverconfig')).body.privateStream;

// Sent as written: the usual clients tidy up an address before asking for it.
const ask = (path, { method = 'GET', headers = {} } = {}) =>
	new Promise((resolve, reject) => {
		http
			.request(
				{ host: '127.0.0.1', port: 8080, agent: false, path, method, headers },
				(res) => {
					let body = '';
					res.on('data', (chunk) => (body += chunk));
					res.on('end', () =>
						resolve({ status: res.statusCode, headers: res.headers, body }),
					);
				},
			)
			.on('error', reject)
			.end();
	});

const connectToChat = async (headers) => {
	const { body } = await request
		.post('/api/chat/register')
		.set(headers)
		.expect(200);
	const socket = new WebSocket(
		`ws://127.0.0.1:8080/ws?accessToken=${encodeURIComponent(body.accessToken)}`,
		{ headers },
	);
	const closed = new Promise((resolve) => socket.on('close', resolve));
	await new Promise((resolve, reject) => {
		socket.on('message', resolve);
		socket.on('error', reject);
	});
	return { closed };
};

afterAll(() => setPrivate({ enabled: false }));

test('a stream is public until it has a password', async () => {
	await request.get('/api/status').expect(200);
	const { body } = await request.get('/api/access').expect(200);
	expect(body).toEqual({ private: false, signedIn: true });

	for (const value of [
		{ enabled: true },
		{ enabled: true, password: 'short' },
	]) {
		const res = await request
			.post('/api/admin/config/privatestream')
			.auth('admin', defaultAdminPassword)
			.send({ value })
			.expect(400);
		expect(res.body.success).toBe(false);
	}
	await request
		.post('/api/admin/config/privatestream')
		.send({ value: { enabled: true, password: PASSWORD } })
		.expect(401);
	await request.get('/api/status').expect(200);
});

test('going private ends the connections of those who are watching', async () => {
	const { closed } = await connectToChat({});
	const settings = await setPrivate({ enabled: true, password: PASSWORD });
	expect(settings).toEqual({
		enabled: true,
		hasPassword: true,
		showLiveState: false,
		guestKey: '',
	});
	await closed;
});

// Everybody else's channels stay open, and have an API of their own.
const PLATFORM =
	/^\/(account|categories|channels|creator|emoji|platform|search)(\/|$)/;

describe('without the password', () => {
	test('no documented route answers, except those of the platform', async () => {
		const open = [];
		for (const { method, path } of loadRoutes()) {
			const target = `/api${path.replace(/{[^}]*}/g, '1')}`;
			const { status, body } = await ask(target, { method });
			const refusedByTheGate =
				status === 401 &&
				(method === 'HEAD' || body.includes('private_stream'));
			// These check a credential of their own.
			const refusedByTheRoute =
				/^\/(admin|integrations)\//.test(path) &&
				(status === 401 || status === 403 || (method === 'OPTIONS' && !body));
			if (!refusedByTheGate && !refusedByTheRoute && !PLATFORM.test(path)) {
				open.push(`${method} ${path}`);
			}
		}
		expect(open.sort()).toEqual(['GET /access', 'POST /access']);
	});

	test('the start page and the lists say nothing about the stream', async () => {
		await sendAdminPayload('config/streamtitle', { value: 'a secret title' });
		// There is no sitemap while the server does not know its address.
		for (const [path, answer] of [
			['/', 200],
			['/api/channels', 200],
			['/api/search?q=secret', 200],
			['/sitemap.xml', 404],
		]) {
			const { status, body } = await ask(path);
			expect([path, status]).toEqual([path, answer]);
			expect(body).not.toMatch(/a secret title|thumbnail\.jpg|\/hls\/stream/);
		}
		await sendAdminPayload('config/streamtitle', { value: '' });
	});

	test.each([
		'/main',
		'/main/',
		'/MAIN/',
		'/api/channels/main',
		'/api/channels/MAIN',
		'/api/channels/main/chat',
		'/embed/video/?channel=main',
		'/index.html',
		'/%69ndex.html',
		'/%68ls/index.html',
		'/%61dmin/index.html',
		'/%61dmin/%2e%2e/index.html',
		'/admin/../index.html',
		'/x/%2e%2e/index.html',
		'/hls/%2e%2e/index.html',
		'/%61pi/integrations/index.html',
		'/%66ederation/index.html',
		'/sw.js/%2e%2e/index.html',
		'/private/index.html',
		'/private/%2e%2e/index.html',
		'/%70rivate/',
		'//index.html',
		'/embed/video/',
		'/embed/video/index.html',
		'/embed/chat/readonly/',
		'/embed/chat/readwrite/',
		'/hls/stream.m3u8',
		'/hls/0/stream.m3u8',
		'/%68ls/stream.m3u8',
		'/thumbnail.jpg',
		'/preview.gif',
		'/customjavascript',
		'/public/',
		'/plugins/x/',
		'/api/plugins/actions',
		'/api/plugins/x/icon',
		'/federation/user/djl/inbox',
		'/federation/user/djl/followers',
		'/.well-known/webfinger?resource=acct:djl@localhost',
		'/.well-known/host-meta',
		'/.well-known/nodeinfo',
		'/.well-known/x-nodeinfo2',
		'/nodeinfo/2.0',
		'/api/v1/instance',
		'/api/yp',
	])('no spelling of an address gets in: %s', async (path) => {
		const { status, headers, body } = await ask(path);
		// The server sends some to their proper address before anything else.
		if (status !== 401) expect([301, 307]).toContain(status);
		expect(body).not.toContain('configHydration');
		if (status === 401) expect(headers['cache-control']).toContain('no-store');
	});

	test('a websocket is refused', async () => {
		const socket = new WebSocket('ws://127.0.0.1:8080/ws?accessToken=x');
		const status = await new Promise((resolve) => {
			socket.on('unexpected-response', (_, res) => resolve(res.statusCode));
			socket.on('error', () => {});
		});
		expect(status).toBe(401);
	});

	test.each([
		'/api/access',
		'/logo',
		'/logo/external',
		'/favicon.ico',
		'/robots.txt',
		'/admin/login/',
		'/manifest.json',
	])('%s stays open', async (path) => {
		expect((await ask(path)).status).toBe(200);
	});

	// They fetch it to check the message that the stream has left their lists.
	test('other servers get the key of the fediverse account, and no more', async () => {
		const { federation, yp } = (await getAdminResponse('serverconfig')).body;
		await sendAdminPayload('config/serverurl', {
			value: 'https://live.example.com',
		});
		await sendAdminPayload('config/federation/enable', { value: true });
		const { username } = federation;
		const actor = `/federation/user/${username}`;
		const headers = { Accept: 'application/activity+json' };

		const { status, body } = await ask(actor, { headers });
		expect(status).toBe(200);
		const { publicKey, ...rest } = JSON.parse(body);
		expect(publicKey.publicKeyPem).toContain('PUBLIC KEY');
		expect(Object.keys(rest).sort()).toEqual([
			'@context',
			'id',
			'inbox',
			'preferredUsername',
			'type',
		]);

		for (const closed of [
			`${actor}/outbox`,
			`${actor}/inbox`,
			'/federation/x',
		]) {
			expect((await ask(closed, { headers })).status).toBe(401);
		}
		expect((await ask(actor, { method: 'POST', headers })).status).toBe(401);

		await sendAdminPayload('config/federation/enable', { value: false });
		await sendAdminPayload('config/serverurl', { value: yp.instanceUrl });
		if (federation.enabled && yp.instanceUrl) {
			await sendAdminPayload('config/federation/enable', { value: true });
		}
	});

	test('opening a page leads to the password and back', async () => {
		const home = await request
			.get('/main/')
			.set(PAGE)
			.redirects(0)
			.expect(302);
		expect(home.headers.location).toBe('/private/?next=%2Fmain%2F');
		const embed = await request
			.get('/embed/video/?autoplay=on')
			.set(PAGE)
			.redirects(0)
			.expect(302);
		expect(embed.headers.location).toBe(
			'/private/?next=%2Fembed%2Fvideo%2F%3Fautoplay%3Don',
		);
	});

	test('link previews show the name and nothing about the stream', async () => {
		const bot = { 'User-Agent': 'WhatsApp/2.23.20.0' };
		await request.get('/main/').set(bot).redirects(0).expect(302);
		const { text } = await request.get('/private/').set(bot).expect(200);
		expect(text).toContain('og:title');
		expect(text).toContain('noindex');
		expect(text).not.toMatch(/thumbnail|preview\.gif|m3u8|embed/);
	});

	test('visitors learn whether it is live only if the owner shows it', async () => {
		const hidden = await request.get('/api/access').expect(200);
		expect(Object.keys(hidden.body).sort()).toEqual([
			'name',
			'private',
			'signedIn',
		]);
		await setPrivate({ showLiveState: true });
		const shown = await request.get('/api/access').expect(200);
		expect(typeof shown.body.online).toBe('boolean');
		await request.get('/api/status').expect(401);
		await setPrivate({ showLiveState: false });
	});

	test('the password is not in the settings, not even as a hash', async () => {
		const { body } = await getAdminResponse('serverconfig');
		expect(Object.keys(body.privateStream).sort()).toEqual([
			'enabled',
			'guestKey',
			'hasPassword',
			'showLiveState',
		]);
	});
});

describe('with the password', () => {
	test('a wrong one gets nothing', async () => {
		const res = await signIn({ password: 'not the password' });
		expect(res.status).toBe(401);
		expect(res.headers['set-cookie']).toBeUndefined();
		expect((await signIn({})).status).toBe(401);
		expect((await signIn({ guestKey: '' })).status).toBe(401);
	});

	test('the right one opens everything and keeps it out of shared caches', async () => {
		const headers = { Cookie: (await signedIn()).join('; ') };
		expect((await request.get('/api/access').set(headers)).body.signedIn).toBe(
			true,
		);
		for (const path of [
			'/embed/video/',
			'/hls/stream.m3u8',
			'/api/config',
			'/api/status',
			'/thumbnail.jpg',
			'/customjavascript',
		]) {
			const res = await request.get(path).set(headers).expect(200);
			expect([path, res.headers['cache-control']]).toEqual([
				path,
				expect.stringMatching(/^private/),
			]);
		}
	});

	test('another website cannot use up the guesses', async () => {
		const body = { password: PASSWORD };
		for (const headers of [
			{ Origin: 'https://evil.test', 'Sec-Fetch-Site': 'cross-site' },
			{ Origin: 'http://evil.test' },
			{ Origin: 'null' },
		]) {
			expect((await signIn(body, headers)).status).toBe(403);
		}
		for (const type of ['text/plain', 'application/x-www-form-urlencoded']) {
			const res = await request
				.post('/api/access')
				.set('Content-Type', type)
				.send(JSON.stringify(body));
			expect(res.status).toBe(415);
		}
		const page = {
			Origin: 'http://127.0.0.1:8080',
			'Sec-Fetch-Site': 'same-origin',
		};
		expect((await signIn(body, page)).status).toBe(200);
	});

	test('a cookie that another site planted does not hide the real one', async () => {
		const [cookie] = await signedIn();
		const Cookie = `djl_stream_viewer=planted; ${cookie}`;
		await request.get('/api/status').set({ Cookie }).expect(200);
	});

	test('the cookie fits the connection', async () => {
		const attributes = async (body, headers) =>
			(await signIn({ password: PASSWORD, ...body }, headers)).headers[
				'set-cookie'
			];
		const https = { 'X-Forwarded-Proto': 'https' };

		const [plain] = await attributes({}, {});
		expect(plain).toMatch(/HttpOnly/);
		expect(plain).toMatch(/SameSite=Lax/);
		expect(plain).toMatch(/Max-Age=2592000/);
		expect(plain).not.toMatch(/Secure/);
		const [secure, ...others] = await attributes({}, https);
		expect(secure).toMatch(/Secure/);
		expect(others).toEqual([]);
		// Inside another website it takes a cookie that counts only there.
		const embedded = await attributes({ embedded: true }, https);
		expect(embedded).toHaveLength(2);
		expect(embedded[1]).toMatch(/Secure; SameSite=None; Partitioned/);
		const { status } = await ask('/api/status', {
			headers: { Cookie: embedded[1].split(';')[0] },
		});
		expect(status).toBe(200);
	});

	test('players send it with basic auth, browsers are not asked to', async () => {
		const player = { 'User-Agent': 'VLC/3.0.21 LibVLC/3.0.21' };
		const refused = await request
			.get('/hls/stream.m3u8')
			.set(player)
			.expect(401);
		expect(refused.headers['www-authenticate']).toContain('Basic');
		const played = await request
			.get('/hls/stream.m3u8')
			.set(player)
			.auth('anyone', PASSWORD)
			.expect(200);
		// From here on it does not depend on what others at its address do.
		await request
			.get('/hls/stream.m3u8')
			.set('Cookie', cookiesOf(played).join('; '))
			.expect(200);
		await request
			.get('/hls/stream.m3u8')
			.set(player)
			.auth('anyone', 'not the password')
			.expect(401);

		const browser = await request
			.get('/hls/stream.m3u8')
			.set('User-Agent', BROWSER)
			.expect(401);
		expect(browser.headers['www-authenticate']).toBeUndefined();
	});

	test('the admin gets in without it', async () => {
		const res = await request
			.post('/api/admin/login')
			.set('X-DJL-Stream-CSRF-Protection', '1')
			.send({ password: defaultAdminPassword })
			.expect(200);
		await request
			.get('/')
			.set('Cookie', cookiesOf(res).join('; '))
			.set(PAGE)
			.redirects(0)
			.expect(200);
		await request.get('/api/status').auth('admin', defaultAdminPassword).expect(200);
	});
});

test('the guest link opens the stream until it is removed', async () => {
	const family = { Cookie: (await signedIn()).join('; ') };
	const make = async () =>
		(await sendAdminPayload('config/privatestream/guestlink', {})).body
			.privateStream.guestKey;

	const key = await make();
	expect(key.length).toBeGreaterThanOrEqual(43);
	expect((await settingsOf()).guestKey).toBe(key);
	const guest = { Cookie: (await signedIn({ guestKey: key })).join('; ') };
	await request.get('/api/status').set(guest).expect(200);
	// In the address it is of no use, so nobody puts it where it gets logged.
	expect((await ask(`/api/status?guestKey=${key}`)).status).toBe(401);
	expect((await signIn({ password: key })).status).toBe(401);

	const { closed } = await connectToChat(guest);
	const second = await make();
	expect(second).not.toBe(key);
	await closed;
	await request.get('/api/status').set(guest).expect(401);
	expect((await signIn({ guestKey: key })).status).toBe(401);

	await request
		.delete('/api/admin/config/privatestream/guestlink')
		.auth('admin', defaultAdminPassword)
		.expect(200);
	expect((await signIn({ guestKey: second })).status).toBe(401);
	await request.get('/api/status').set(family).expect(200);
});

test('a new password, and going private again, sign everybody out', async () => {
	let headers = { Cookie: (await signedIn()).join('; ') };
	const { closed } = await connectToChat(headers);
	await setPrivate({ password: 'another password' });
	await closed;
	await request.get('/api/status').set(headers).expect(401);
	expect((await signIn({ password: PASSWORD })).status).toBe(401);

	headers = {
		Cookie: (await signedIn({ password: 'another password' })).join('; '),
	};
	await setPrivate({ enabled: false });
	await request.get('/api/status').expect(200);
	await setPrivate({ enabled: true });
	await request.get('/api/status').set(headers).expect(401);
	await setPrivate({ password: PASSWORD });
});

test('guesses are limited for each address, on every way in', async () => {
	const from = (address) => ({ 'X-Forwarded-For': address });
	const guesser = from('203.0.113.50');
	const answers = await Promise.all(
		Array.from({ length: 60 }, (_, i) =>
			signIn({ password: `guess number ${i}` }, guesser),
		),
	);
	const statuses = answers.map((res) => res.status);
	expect(statuses.filter((status) => status === 401).length).toBeLessThan(55);
	expect(statuses).toContain(429);

	// Even the right password says nothing now.
	expect((await signIn({ password: PASSWORD }, guesser)).status).toBe(429);
	const basic = await request
		.get('/hls/stream.m3u8')
		.set(guesser)
		.auth('anyone', PASSWORD);
	expect(basic.status).toBe(401);
	expect(
		(await signIn({ password: PASSWORD }, from('203.0.113.51'))).status,
	).toBe(200);
});

test('a public stream is open again and has no password page', async () => {
	await setPrivate({ enabled: false });
	await request.get('/').expect(200);
	const res = await request.get('/hls/stream.m3u8').expect(200);
	expect(res.headers['cache-control']).not.toContain('private');
	const page = await request.get('/private/').redirects(0).expect(302);
	expect(page.headers.location).toBe('/');
});
