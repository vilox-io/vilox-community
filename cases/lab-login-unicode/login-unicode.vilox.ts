import { expect, test } from '@vilox/test';

test('login form keeps CJK, emoji and combining characters intact', {
  timeoutMs: 90000,
}, async context => {
  await context.app.terminate();
  await context.app.launch();
  const nav = context.ui.getByTestId('lab-nav-login');
  await nav.scrollIntoViewIfNeeded({ direction: 'up' });
  await nav.click();

  const value = '小明 👩‍💻 cafe\u0301';
  const input = context.ui.getByTestId('lab-login-nickname');
  await input.fill(value);

  await expect(context.ui.getByTestId('lab-login-nickname-echo'), 'echo')
    .toHaveText('Nickname: ' + value);
  await expect(context.ui.getByTestId('lab-login-nickname-length'), 'length')
    .toHaveText('Length: ' + value.length);
  await expect(await input.inputValue(), 'readback').toEqual(value);
});
