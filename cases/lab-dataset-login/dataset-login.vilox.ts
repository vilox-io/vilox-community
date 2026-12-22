import { expect, test } from '@vilox/test';

interface UsersDataset {
  users: Array<{ nickname: string; role: string }>;
}

test('dataset-backed nickname drives the login form', {
  timeoutMs: 90000,
}, async context => {
  const dataset = await context.data.json<UsersDataset>('sample-users', 'content.json');
  const user = dataset.users[0];

  await context.app.terminate();
  await context.app.launch();
  const nav = context.ui.getByTestId('lab-nav-login');
  await nav.scrollIntoViewIfNeeded({ direction: 'up' });
  await nav.click();

  const input = context.ui.getByTestId('lab-login-nickname');
  await input.fill(user.nickname);

  await expect(context.ui.getByTestId('lab-login-nickname-echo'), 'echo')
    .toHaveText('Nickname: ' + user.nickname);
  await expect(context.ui.getByTestId('lab-login-nickname-length'), 'length')
    .toHaveText('Length: ' + user.nickname.length);
});
