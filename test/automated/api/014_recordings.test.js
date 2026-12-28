var request = require('supertest');
request = request('http://127.0.0.1:8080');

const { defaultAdminPassword } = require('./lib/admin');

const sendAdminRequest = require('./lib/admin').sendAdminRequest;
const failAdminRequest = require('./lib/admin').failAdminRequest;
const getAdminResponse = require('./lib/admin').getAdminResponse;

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

const list = async () => (await getAdminResponse('recordings')).body.recordings;

// Waits until the latest recording is in a state, and for some video in it.
const waitForState = async (state) => {
	for (let i = 0; i < 40; i++) {
		const [latest] = await list();
		if (latest && latest.state === state && latest.durationSeconds > 2) {
			return latest;
		}
		await sleep(500);
	}
	throw new Error(`no recording is ${state}: ${JSON.stringify(await list())}`);
};

const asAdmin = (method, path) =>
	request[method]('/api/admin/' + path).auth('admin', defaultAdminPassword);

// supertest reads a video as nothing at all without this.
const asBuffer = (res, done) => {
	const chunks = [];
	res.on('data', (chunk) => chunks.push(chunk));
	res.on('end', () => done(null, Buffer.concat(chunks)));
};

let recording;

test('nothing is recorded by default', async () => {
	const config = await getAdminResponse('serverconfig');
	expect(config.body.recordings).toEqual({ enabled: false, limitGigabytes: 0 });

	const res = await getAdminResponse('recordings');
	expect(res.body.recordings).toEqual([]);
	expect(res.body.disk.freeBytes).toBeGreaterThan(0);
	expect(res.body.disk.reservedBytes).toBeGreaterThan(0);
});

test('refuse settings that make no sense', async () => {
	await failAdminRequest('config/recordings/enabled', 'yes');
	await failAdminRequest('config/recordings/limit', -1);
	await failAdminRequest('config/recordings/limit', 1.5);
	await failAdminRequest('config/recordings/limit', 'all');
});

test('set a limit for recordings', async () => {
	await sendAdminRequest('config/recordings/limit', 25);
	const config = await getAdminResponse('serverconfig');
	expect(config.body.recordings.limitGigabytes).toBe(25);
	await sendAdminRequest('config/recordings/limit', 0);
});

test('record the stream that is live', async () => {
	await sendAdminRequest('config/recordings/enabled', true);
	recording = await waitForState('recording');
	expect(recording.id).toMatch(/^\d{4}-\d{2}-\d{2}_\d{2}-\d{2}-\d{2}$/);

	// It can't be used while it is being written.
	await asAdmin('get', 'recordings/' + recording.id).expect(409);
	await asAdmin('delete', 'recordings/' + recording.id).expect(409);

	await sendAdminRequest('config/recordings/enabled', false);
	recording = await waitForState('ready');
	expect(recording.sizeBytes).toBeGreaterThan(1000);
	expect(new Date(recording.startTime).getTime()).toBeLessThan(Date.now());
}, 60000);

test('the stream goes on', async () => {
	const res = await request.get('/api/status').expect(200);
	expect(res.body.online).toBe(true);
});

test('download a recording', async () => {
	const res = await asAdmin('get', 'recordings/' + recording.id)
		.buffer(true)
		.parse(asBuffer)
		.expect(200);
	expect(res.headers['content-type']).toBe('video/mp4');
	expect(res.headers['accept-ranges']).toBe('bytes');
	expect(res.headers['content-disposition']).toMatch(/^attachment; filename/);
	expect(res.headers['cache-control']).toContain('no-store');
	expect(res.body.length).toBe(recording.sizeBytes);
	// The header of an ordinary MP4, and not of one that was cut off.
	expect(res.body.toString('latin1', 4, 8)).toBe('ftyp');
	expect(res.body.toString('latin1', 36, 40)).toBe('mdat');
});

test('go on with a download that was interrupted', async () => {
	const { sizeBytes } = recording;
	const res = await asAdmin('get', 'recordings/' + recording.id)
		.set('Range', `bytes=${sizeBytes - 10}-`)
		.buffer(true)
		.parse(asBuffer)
		.expect(206);
	expect(res.headers['content-range']).toBe(
		`bytes ${sizeBytes - 10}-${sizeBytes - 1}/${sizeBytes}`,
	);
	expect(res.body.length).toBe(10);
});

test('nobody but the admin can use recordings', async () => {
	const path = '/api/admin/recordings';
	await request.get(path).expect(401);
	await request.get(`${path}/${recording.id}`).expect(401);
	await request.get(`${path}/${recording.id}`).auth('admin', 'wrong').expect(401);
	await request.delete(`${path}/${recording.id}`).expect(401);

	for (const address of [
		`/recordings/${recording.id}.mp4`,
		`/data/recordings/${recording.id}.mp4`,
		`/public/..%2Frecordings/${recording.id}.mp4`,
		`/hls/..%2Frecordings/${recording.id}.mp4`,
	]) {
		const res = await request.get(address);
		expect(res.headers['content-type'] || '').not.toContain('video');
	}
});

test('no other file can be downloaded or deleted', async () => {
	for (const id of [
		'2020-01-01_00-00-00',
		'djl-stream.db',
		'..%2Fdjl-stream.db',
		'..%2F..%2Fgo.mod',
		'%2Fetc%2Fpasswd',
		`..%2Frecordings%2F${recording.id}`,
		`${recording.id}.mp4`,
		`${recording.id}%00`,
	]) {
		await asAdmin('get', 'recordings/' + id).expect(404);
		await asAdmin('delete', 'recordings/' + id).expect(404);
	}
});

test('delete a recording', async () => {
	await asAdmin('delete', 'recordings/' + recording.id).expect(200);
	await asAdmin('get', 'recordings/' + recording.id).expect(404);
	expect((await list()).map(({ id }) => id)).not.toContain(recording.id);
});
