const { test } = require('@jest/globals');
var request = require('supertest');
request = request('http://127.0.0.1:8080');

const { defaultAdminPassword } = require('./lib/admin');

const { registerChat, connectChat } = require('./lib/chat');
const {
	getAdminResponse,
	sendAdminPayload,
	sendAdminRequest,
	failAdminRequest,
} = require('./lib/admin');
const { randomString } = require('./lib/rand');

const blockedWord = 'turnip' + randomString(8).toLowerCase();

let visitor;
let moderator;

function timeOut(userId, minutes, accessToken) {
	return request
		.post(`/api/chat/users/settimeout?accessToken=${accessToken}`)
		.send({ userId, minutes });
}

async function findUser(id) {
	const response = await getAdminResponse('users?limit=100');
	return response.body.results.find((user) => user.id === id);
}

const isFrom = (text) => (event) =>
	event.type === 'CHAT' && event.body.includes(text);
const isRefusal = (text) => (event) =>
	event.type === 'CHAT_ACTION' && event.body.includes(text);

beforeAll(async () => {
	// The tests send more messages than a person would.
	await sendAdminRequest('config/chat/spamprotectionenabled', false);
	visitor = await registerChat();
	moderator = await registerChat();
	await sendAdminPayload('chat/users/setmoderator', {
		userId: moderator.id,
		isModerator: true,
	});
});

afterAll(async () => {
	await sendAdminRequest('config/chat/blockedwords', []);
	await sendAdminRequest('config/chat/spamprotectionenabled', true);
});

test('a timeout keeps a visitor from writing in every connection', async () => {
	const first = await connectChat(visitor.accessToken);
	const second = await connectChat(visitor.accessToken);
	const other = await connectChat(moderator.accessToken);
	first.send({ type: 'CHAT', body: 'before the timeout' });
	await other.waitFor(isFrom('before the timeout'));

	const response = await timeOut(visitor.id, 10, moderator.accessToken);
	expect(response.status).toBe(200);
	expect(response.body.success).toBe(true);

	for (const connection of [first, second]) {
		const info = await connection.waitFor(
			(event) => event.type === 'CONNECTED_USER_INFO' && event.timeoutUntil,
		);
		const left = new Date(info.timeoutUntil) - new Date(info.timestamp);
		expect(left).toBeGreaterThan(9 * 60 * 1000);
		expect(left).toBeLessThanOrEqual(10 * 60 * 1000);

		connection.send({ type: 'CHAT', body: 'during the timeout' });
		await connection.waitFor(isRefusal('write again in 10 minutes'));
	}

	first.send({ type: 'NAME_CHANGE', newName: 'during' + randomString(5) });
	await first.waitFor(isRefusal('write again in 10 minutes'));

	other.send({ type: 'CHAT', body: 'from the moderator' });
	await first.waitFor(isFrom('from the moderator'));
	expect(other.events.filter(isFrom('during the timeout'))).toHaveLength(0);
	expect(other.events.filter((e) => e.type === 'NAME_CHANGE')).toHaveLength(0);

	first.close();
	second.close();
	other.close();
});

test('a timeout survives a reconnect', async () => {
	const connection = await connectChat(visitor.accessToken);
	const info = await connection.waitFor(
		(event) => event.type === 'CONNECTED_USER_INFO',
	);
	expect(info.timeoutUntil).toBeTruthy();
	connection.close();
});

test('only the admin and moderators see that somebody is timed out', async () => {
	expect((await findUser(visitor.id)).timeoutUntil).toBeTruthy();

	const messages = await getAdminResponse('chat/messages');
	const fromVisitor = messages.body.find((m) => m.user?.id === visitor.id);
	expect(fromVisitor.user.timeoutUntil).toBeTruthy();
	expect(fromVisitor.body).toContain('before the timeout');

	const details = await request
		.get(
			`/api/moderation/chat/user/${visitor.id}?accessToken=${moderator.accessToken}`,
		)
		.expect(200);
	expect(details.body.user.timeoutUntil).toBeTruthy();

	const timeout = await request
		.get(
			`/api/moderation/chat/user/${visitor.id}/timeout?accessToken=${moderator.accessToken}`,
		)
		.expect(200);
	expect(Object.keys(timeout.body)).toStrictEqual(['timeoutUntil']);
	await request
		.get(
			`/api/moderation/chat/user/${visitor.id}/timeout?accessToken=${visitor.accessToken}`,
		)
		.expect(401);

	const history = await request
		.get(`/api/chat?accessToken=${visitor.accessToken}`)
		.expect(200);
	expect(JSON.stringify(history.body)).not.toContain('timeoutUntil');
});

test('a visitor can write again once the timeout is ended', async () => {
	const connection = await connectChat(visitor.accessToken);
	await timeOut(visitor.id, 0, moderator.accessToken).expect(200);
	await connection.waitFor(
		(event) => event.type === 'CONNECTED_USER_INFO' && !event.timeoutUntil,
	);
	connection.send({ type: 'CHAT', body: 'after the timeout' });
	await connection.waitFor(isFrom('after the timeout'));
	connection.close();

	expect((await findUser(visitor.id)).timeoutUntil).toBeUndefined();
});

test('moderators can only time out visitors', async () => {
	const colleague = await registerChat();
	await sendAdminPayload('chat/users/setmoderator', {
		userId: colleague.id,
		isModerator: true,
	});

	for (const id of [colleague.id, moderator.id, 'nobody']) {
		const response = await timeOut(id, 1, moderator.accessToken).expect(400);
		expect(response.body.success).toBe(false);
	}
	await timeOut(moderator.id, 1, visitor.accessToken).expect(401);

	await sendAdminPayload('chat/users/settimeout', {
		userId: colleague.id,
		minutes: 1,
	});
	await timeOut(colleague.id, 0, colleague.accessToken).expect(400);
	expect((await findUser(colleague.id)).timeoutUntil).toBeTruthy();
	await sendAdminPayload('chat/users/settimeout', {
		userId: colleague.id,
		minutes: 0,
	});
});

test('bots cannot be timed out', async () => {
	const response = await sendAdminPayload('accesstokens/create', {
		name: 'timeout bot ' + randomString(5),
		scopes: ['CAN_SEND_MESSAGES'],
	});
	const users = await getAdminResponse('users?limit=100&status=bots');
	const bot = users.body.results.find(
		(user) => user.displayName === response.body.displayName,
	);
	await request
		.post('/api/admin/chat/users/settimeout')
		.auth('admin', defaultAdminPassword)
		.send({ userId: bot.id, minutes: 1 })
		.expect(400);
});

test('a timeout has one of the known lengths', async () => {
	for (const minutes of [2, -1, 100000, undefined]) {
		await timeOut(visitor.id, minutes, moderator.accessToken).expect(400);
	}
});

test('blocked words are refused for visitors only', async () => {
	await sendAdminRequest('config/chat/blockedwords', [
		blockedWord,
		'禁止語',
		` ${blockedWord.toUpperCase()} `,
	]);

	const writer = await connectChat(visitor.accessToken);
	const other = await connectChat(moderator.accessToken);

	for (const body of [
		`a ${blockedWord.toUpperCase()}!`,
		blockedWord.replace('p', '**p**'),
		blockedWord.replace('p', '[p](https://example.com)'),
		'これは禁止語です',
	]) {
		const refusals = writer.events.filter(isRefusal('not allowed')).length;
		writer.send({ type: 'CHAT', body });
		await writer.waitFor(
			() =>
				writer.events.filter(isRefusal('not allowed')).length === refusals + 1,
		);
	}

	writer.send({ type: 'CHAT', body: `${blockedWord}s are fine` });
	await other.waitFor(isFrom('are fine'));
	other.send({ type: 'CHAT', body: `the moderator says ${blockedWord}` });
	await writer.waitFor(isFrom('the moderator says'));
	await other.waitFor(isFrom('the moderator says'));

	expect(other.events.filter((e) => e.type === 'CHAT')).toHaveLength(2);
	expect(other.events.filter(isRefusal('not allowed'))).toHaveLength(0);
	writer.close();
	other.close();
});

test('blocked words are refused in names', async () => {
	const writer = await connectChat(visitor.accessToken);
	const other = await connectChat(moderator.accessToken);
	writer.send({ type: 'NAME_CHANGE', newName: `x ${blockedWord}` });
	await writer.waitFor(isRefusal('You cannot change your name'));
	writer.send({ type: 'CHAT', body: 'still here' });
	await other.waitFor(isFrom('still here'));
	expect(other.events.filter((e) => e.type === 'NAME_CHANGE')).toHaveLength(0);
	writer.close();
	other.close();

	const response = await request
		.post('/api/chat/register')
		.send({ displayName: `x ${blockedWord}` })
		.expect(200);
	expect(response.body.displayName).not.toContain(blockedWord);
	expect(response.body.message).toContain('is not allowed in this chat');
});

test('only the admin gets the list of blocked words', async () => {
	const admin = await getAdminResponse('serverconfig');
	expect(admin.body.blockedWords).toStrictEqual([blockedWord, '禁止語']);

	for (const path of ['/api/config', '/api/status', '/']) {
		const response = await request.get(path).expect(200);
		expect(response.text).not.toContain(blockedWord);
		expect(response.text).not.toContain('blockedWords');
	}
	await request.post('/api/admin/config/chat/blockedwords').expect(401);
});

test('a list of blocked words has limits', async () => {
	await failAdminRequest('config/chat/blockedwords', ['a'.repeat(51)]);
	await failAdminRequest('config/chat/blockedwords', ['a*']);
	await failAdminRequest('config/chat/blockedwords', 'not a list');
	await failAdminRequest(
		'config/chat/blockedwords',
		Array.from({ length: 501 }, (_, i) => `word${i}`),
	);
	const config = await getAdminResponse('serverconfig');
	expect(config.body.blockedWords).toStrictEqual([blockedWord, '禁止語']);
});
