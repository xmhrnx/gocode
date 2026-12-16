function runPageCommand(command) {
  const report = output => JSON.stringify({ output });
  const fail = error => JSON.stringify({ error });
  if (!['https:', 'http:'].includes(location.protocol) || !document.body) {
    return fail('Open a web page in the browser panel first.');
  }

  const refs = Symbol.for('gocode.browser.refs');
  const visible = el => {
    const rect = el.getBoundingClientRect();
    const style = getComputedStyle(el);
    return rect.width > 0 && rect.height > 0 &&
      style.visibility === 'visible' && !el.closest('[aria-hidden="true"], [inert]');
  };
  const disabled = el => el.matches(':disabled, [aria-disabled="true"]');
  const clean = (text, limit = 120) => (text || '').replace(/\s+/g, ' ').trim().slice(0, limit);
  const name = el => clean(el.getAttribute('aria-label') ||
    (el.getAttribute('aria-labelledby') || '').split(/\s+/)
      .map(id => document.getElementById(id)?.innerText || '').join(' ').trim() ||
    el.labels?.[0]?.innerText || el.getAttribute('placeholder') ||
    el.innerText || el.getAttribute('title') || el.querySelector('img[alt]')?.alt ||
    el.getAttribute('name'));

  if (command.action === 'snapshot') {
    const selector = [
      'a[href]', 'button', 'input:not([type="hidden"])', 'textarea', 'select', 'summary',
      '[role="button"]', '[role="link"]', '[role="checkbox"]', '[role="radio"]',
      '[role="switch"]', '[role="tab"]', '[role="menuitem"]', '[role="textbox"]',
      '[contenteditable=""]', '[contenteditable="true"]', '[onclick]',
    ].join(',');
    const onscreen = [];
    const offscreen = [];
    for (const el of document.querySelectorAll(selector)) {
      if (!(el instanceof HTMLElement) || !visible(el)) continue;
      const rect = el.getBoundingClientRect();
      const group = rect.bottom > 0 && rect.top < innerHeight ? onscreen : offscreen;
      if (group.length < command.maxRefs) group.push(el);
    }
    const elements = onscreen.concat(offscreen).slice(0, command.maxRefs);
    const lines = elements.map((el, index) => {
      const id = command.base + index;
      const tag = el.tagName.toLowerCase();
      const role = el.getAttribute('role') || (tag === 'a' ? 'link' : tag);
      const detail = tag === 'input' ? ' type=' + el.type : '';
      const label = name(el);
      const href = tag === 'a' ? ' → ' + clean(el.href, 250) : '';
      const rect = el.getBoundingClientRect();
      const outside = rect.bottom <= 0 || rect.top >= innerHeight ? ' (off screen)' : '';
      return '[' + id + '] ' + role + detail +
        (label ? ' ' + JSON.stringify(label) : '') + href + (disabled(el) ? ' (disabled)' : '') + outside;
    });
    document[refs] = { url: location.href, base: command.base, elements };
    const text = document.body.innerText.replace(/[ \t]+/g, ' ').replace(/\n\s*\n+/g, '\n').trim();
    const offset = command.offset || 0;
    const end = offset + command.maxText;
    return report('URL: ' + location.href + '\nTitle: ' + clean(document.title, 200) +
      '\n\nControls:\n' + (lines.join('\n') || '(none)') +
      '\n\nPage text:\n' + text.slice(offset, end) +
      (text.length > end ? '\n… Use snapshot with offset ' + end + ' to read more page text.' : ''));
  }

  let el;
  if (command.ref) {
    const snapshot = document[refs];
    el = snapshot?.url === location.href && snapshot.elements[command.ref - snapshot.base];
    if (!el?.isConnected || !visible(el)) {
      return fail('That element ref is stale. Take a fresh snapshot.');
    }
  }

  if (command.action === 'scroll') {
    if (el) {
      el.scrollIntoView({ block: 'center', inline: 'nearest' });
    } else {
      const viewport = innerHeight * 0.8;
      switch (command.direction) {
        case 'top': window.scrollTo(0, 0); break;
        case 'bottom': window.scrollTo(0, document.scrollingElement.scrollHeight); break;
        case 'up': window.scrollBy(0, -viewport); break;
        default: window.scrollBy(0, viewport);
      }
    }
    return report('Scrolled the page.');
  }

  if (!el || disabled(el)) return fail('That control is disabled. Take a fresh snapshot.');
  el.scrollIntoView({ block: 'center', inline: 'nearest' });
  el.focus({ preventScroll: true });

  function activate() {
    const link = el.closest('a[href]');
    if (link && !['https:', 'http:'].includes(link.protocol)) {
      return fail('Only HTTP or HTTPS links can be opened by this tool.');
    }
    const newWindow = link?.target.toLowerCase() === '_blank';
    if (newWindow) link.target = '_self';
    try {
      el.click();
    } finally {
      if (newWindow) link.target = '_blank';
    }
    return report('Clicked [' + command.ref + ']. Take a fresh snapshot to check the result.');
  }

  if (command.action === 'click') return activate();
  if (command.action === 'enter') {
    const field = el instanceof HTMLInputElement;
    const proceed = el.dispatchEvent(new KeyboardEvent('keydown', {
      key: 'Enter', code: 'Enter', bubbles: true, cancelable: true,
    }));
    el.dispatchEvent(new KeyboardEvent('keyup', { key: 'Enter', code: 'Enter', bubbles: true }));
    if (proceed) {
      if (field && el.form) el.form.requestSubmit();
      else if (el.matches('a[href], button, [role="button"], input[type="submit"]')) return activate();
    }
    return report('Pressed Enter on [' + command.ref + '].');
  }
  if (command.action === 'type') {
    const textarea = el instanceof HTMLTextAreaElement;
    const input = el instanceof HTMLInputElement &&
      ['text', 'search', 'password', 'email', 'tel', 'url', 'number'].includes(el.type);
    if ((input || textarea) && !el.readOnly) {
      const value = (command.append ? el.value : '') + command.text;
      const prototype = textarea ? HTMLTextAreaElement.prototype : HTMLInputElement.prototype;
      Object.getOwnPropertyDescriptor(prototype, 'value').set.call(el, value);
      el.dispatchEvent(new Event('input', { bubbles: true, composed: true }));
      el.dispatchEvent(new Event('change', { bubbles: true }));
    } else if (el.isContentEditable) {
      const range = document.createRange();
      range.selectNodeContents(el);
      if (command.append) range.collapse(false);
      const selection = window.getSelection();
      selection.removeAllRanges();
      selection.addRange(range);
      document.execCommand(command.text === '' ? 'delete' : 'insertText', false, command.text);
    } else {
      return fail('That control is not an editable text field.');
    }
    return report('Typed into [' + command.ref + '].');
  }
  return fail('Unknown page action.');
}
