import { expect, test } from '@vilox/test';

test('dialog confirmation updates the overlay screen', {
  timeoutMs: 60000,
}, async context => {
  await context.app.terminate();
  await context.app.launch();
  const nav = context.ui.getByTestId('lab-nav-overlay');
  await nav.scrollIntoViewIfNeeded({ direction: 'up' });
  await nav.click();

  await context.ui.getByTestId('lab-overlay-open-dialog').click();
  await expect(context.ui.getByText('确认删除？'), 'prompt').toBeVisible();
  await context.ui.getByTestId('lab-dialog-confirm').click();

  await expect(context.ui.getByTestId('lab-overlay-dialog-result'), 'dialog')
    .toHaveText('Dialog: confirmed');
});
