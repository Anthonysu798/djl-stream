var request = require('supertest');
request = request('http://127.0.0.1:8080');

const { defaultAdminPassword } = require('./lib/admin');

test('main page requires no auth', async () => {
	await request.get('/').expect(200);
});

test('admin without trailing slash redirects', async () => {
	await request.get('/admin').expect(301);
});

test('admin with trailing slash requires auth', async () => {
	await request.get('/admin/').expect(401);
});

const BROWSER = 'Mozilla/5.0 (X11; Linux x86_64)';

test('a browser is sent to the sign-in page and back', async () => {
	const visit = await request
		.get('/admin/logs/')
		.set('User-Agent', BROWSER)
		.set('Accept', 'text/html')
		.expect(302);
	expect(visit.headers.location).toBe('/admin/login/?next=%2Fadmin%2Flogs%2F');
	await request.get('/admin/login/').expect(200);
});

test('only API clients are asked for basic auth', async () => {
	const client = await request.get('/api/admin/status').expect(401);
	expect(client.headers['www-authenticate']).toContain('Basic');
	const browser = await request
		.get('/api/admin/status')
		.set('User-Agent', BROWSER)
		.expect(401);
	expect(browser.headers['www-authenticate']).toBeUndefined();
});

// Checking a password is slow by design, more so on a busy machine.
const PASSWORD_TIMEOUT = 30000;

const post = (path, body) =>
	request.post(path).set('X-DJL-Stream-CSRF-Protection', '1').send(body);

const signIn = async () => {
	const r = await post('/api/admin/login', { password: defaultAdminPassword });
	expect(r.status).toBe(200);
	return r.headers['set-cookie'][0].split(';')[0];
};

test(
	'signing in starts a session and signing out ends it',
	async () => {
		const wrong = await post('/api/admin/login', { password: 'wrong' });
		expect(wrong.status).toBe(401);
		expect(wrong.headers['set-cookie']).toBeUndefined();

		const cookie = await signIn();
		await request.get('/api/admin/status').set('Cookie', cookie).expect(200);

		await post('/api/admin/logout').set('Cookie', cookie).expect(200);
		await request.get('/api/admin/status').set('Cookie', cookie).expect(401);
	},
	PASSWORD_TIMEOUT,
);

test(
	'no admin page can be shown inside another website',
	async () => {
		const cookie = await signIn();
		for (const path of [
			'/admin/',
			'/admin/authorize/',
			'/admin/authorize/index.html',
			'/admin/%61uthorize/',
			'/%61dmin/authorize/',
		]) {
			const r = await request.get(path).set('Cookie', cookie).redirects(2);
			expect([path, r.status, r.headers['x-frame-options']]).toEqual([
				path,
				200,
				'DENY',
			]);
		}
		const signInPage = await request.get('/admin/login/').expect(200);
		expect(signInPage.headers['x-frame-options']).toBe('DENY');
	},
	PASSWORD_TIMEOUT,
);

const paths = [
	'/admin/config/general/',
	'/admin/config/server/',
	'/admin/config-video',
	'/admin/config-chat/',
	'/admin/config-federation/',
	'/admin/config-notify',
	'/admin/federation/followers/',
	'/admin/chat/messages',
	'/admin/viewer-info/',
	'/admin/users/',
	'/admin/stream-health',
	'/admin/hardware-info/',
	// Some APIs too
	'/api/admin/status',
	'/api/admin/serverconfig',
	'/api/admin/chat/clients',
	'/api/admin/chat/messages',
	'/api/admin/followers',
	'/api/admin/prometheus',
];

// Test a bunch of paths to make sure random different pages don't slip by for some reason.
// Technically this shouldn't be possible but it's a sanity check anyway.
paths.forEach((path) => {
	test(`admin path ${path} requires auth and should fail`, async () => {
		await request.get(path).expect(401);
	});
});

// Try them again with auth. Some with trailing slashes some without.
// Allow redirects.
paths.forEach((path) => {
	test(`admin path ${path} requires auth and should pass`, async () => {
		const r = await request.get(path).auth('admin', defaultAdminPassword);
		expect([200, 301]).toContain(r.status);
	});
});

// A wrong or expired fediverse OTP code returns a JSON error rather than a
// bodyless 403 the web client can't parse. Regression test for #4696.
test('fediverse verify with a bad code returns a JSON error', async () => {
	const r = await request
		.post('/api/auth/fediverse/verify?accessToken=nonexistent-token')
		.send({ code: '000000' })
		.expect(400);
	expect(r.body.success).toBe(false);
	expect(typeof r.body.message).toBe('string');
	expect(r.body.message.length).toBeGreaterThan(0);
});
