(() => {
  'use strict';

  const get = id => document.getElementById(id);
  const incident = get('incident');
  const question = get('question');
  let projects = [];
  let pending = null;
  let busy = false;

  async function invoke(capabilityId, input = {}) {
    const bridge = window.__TAURI_INTERNALS__;
    if (typeof bridge?.invoke !== 'function') throw new Error('请从 HiMind Agent 的插件视图打开。');
    return bridge.invoke('invoke_plugin_view_capability', { capabilityId, input });
  }

  function own(method, input) {
    return invoke('exhibit-svn-support.' + method, input);
  }

  function element(tag, text) {
    const el = document.createElement(tag);
    el.textContent = text;
    return el;
  }

  function report(node, text, failed = false) {
    node.textContent = text;
    node.classList.toggle('error', failed);
  }

  function explain(error) {
    return typeof error === 'string' ? error : error?.message || '操作未完成，请核对项目和权限。';
  }

  async function exclusive(run) {
    if (busy) return;
    busy = true;
    const controls = ['reload', 'fields', 'inspect', 'prepare', 'ingest'].map(get);
    controls.forEach(control => { control.disabled = true; });
    try {
      await run();
    } finally {
      controls.forEach(control => { control.disabled = false; });
      busy = false;
    }
  }

  function clearResult() {
    pending = null;
    get('handoff').hidden = true;
    get('checks').replaceChildren();
    for (const id of ['receipt', 'summary', 'draft', 'status']) report(get(id), '');
  }

  function refreshDirectories() {
    const project = projects.find(p => p.id === get('project').value);
    const directories = project?.directories ?? [];
    get('workspace').replaceChildren(new Option('不读取工作副本', ''),
      ...directories.map(d => new Option(d.name + ' · ' + d.id, d.id)));
    get('workspace').disabled = directories.length === 0;
  }

  function refreshProjects() {
    return exclusive(async () => {
      clearResult();
      projects = [];
      get('project').replaceChildren(new Option('暂不选择', ''));
      refreshDirectories();
      report(get('registry'), '正在读取登记项目…');
      try {
        projects = await own('projects');
        get('project').append(...projects.map(p => new Option(p.name + ' · ' + p.id, p.id)));
        report(get('registry'), projects.length ? '' : '暂无在用项目，仍可核对手动提供的记录。');
      } catch (error) {
        report(get('registry'), '项目来源不可用。' + explain(error), true);
      }
    });
  }

  function adjustTarget() {
    const enabled = ['enabled', 'paused'].includes(get('binding').value);
    const input = incident.elements.target_group;
    get('target').hidden = !enabled;
    input.disabled = !enabled;
    input.required = enabled;
    if (!enabled) input.value = '';
  }

  function diagnose(method) {
    if (busy || !incident.reportValidity()) return;
    const diagnostic = Object.fromEntries([...new FormData(incident)]
      .map(([key, value]) => [key, value.trim()]).filter(([, value]) => value));
    if (diagnostic.feedback_id) diagnostic.source_kind = 'group';
    clearResult();
    return exclusive(async () => {
      report(get('status'), '正在核对…');
      try {
        const result = await own(method, { diagnostic });
        if (method === 'inspect') {
          const names = { revision: '修订号', notification: '通知', binding: '接收群' };
          get('checks').replaceChildren(...result.checks.map(check => {
            const li = document.createElement('li');
            li.append(element('h3', names[check.kind]), element('strong', check.fact),
              element('p', '依据 · ' + check.source), element('p', check.next));
            return li;
          }));
          report(get('status'), '请按证据来源逐项复核。');
        } else {
          get('draft').textContent = result.draft;
          const todo = result.todo;
          get('summary').textContent = [todo.project_id, todo.summary, todo.message_ref].filter(Boolean).join(' · ');
          pending = todo;
          get('handoff').hidden = false;
          get('ingest').hidden = false;
          report(get('status'), '请核对跟进记录和待办摘要。');
        }
      } catch (error) {
        report(get('status'), explain(error), true);
      }
    });
  }

  function submitFollowUp() {
    if (!pending) return;
    return exclusive(async () => {
      report(get('receipt'), '正在等待宿主确认…');
      try {
        const receipt = await invoke('host.todo.ingest.v1', pending);
        if (!receipt?.todo_id || !receipt.status || typeof receipt.replayed !== 'boolean') {
          throw new Error('回执不完整，请先在个人待办核对。');
        }
        const label = receipt.replayed ? '已存在，保留原进度' : '已投递';
        report(get('receipt'), [label, receipt.todo_id, receipt.status].join(' · '));
        pending = null;
        get('ingest').hidden = true;
      } catch (error) {
        const message = explain(error);
        let result = '尚未确认投递，请核对个人待办。';
        if (/冲突|不一致|conflict/i.test(message)) result = '来源冲突，请核对原待办的项目和摘要。';
        if (/取消|拒绝|授权|许可|cancel|denied/i.test(message)) result = '未获授权，已停止投递。';
        report(get('receipt'), result + message, true);
      }
    });
  }

  incident.addEventListener('input', clearResult);
  incident.addEventListener('change', clearResult);
  get('project').addEventListener('change', refreshDirectories);
  get('binding').addEventListener('change', adjustTarget);
  get('reload').addEventListener('click', refreshProjects);
  incident.addEventListener('submit', event => {
    event.preventDefault();
    diagnose('inspect');
  });
  get('prepare').addEventListener('click', () => diagnose('follow-up'));
  get('ingest').addEventListener('click', submitFollowUp);

  question.addEventListener('input', () => get('reply').replaceChildren());
  question.addEventListener('submit', async event => {
    event.preventDefault();
    const form = Object.fromEntries(new FormData(question));
    const output = get('reply');
    const controls = [...question.querySelectorAll('fieldset, button')];
    controls.forEach(c => { c.disabled = true; });
    report(output, '正在查阅帮助…');
    try {
      const reply = await own('preview', form);
      output.replaceChildren(element('h3', reply.state === 'draft' ? '待审草稿' : '待人工确认'));
      if (reply.text) output.append(element('pre', reply.text));
      output.append(element('p', reply.review_reason));
      for (const ref of reply.references || []) {
        const details = document.createElement('details');
        details.append(element('summary', ref.title), element('p', ref.text));
        if (ref.url) details.append(element('p', ref.url));
        output.append(details);
      }
    } catch (error) {
      report(output, explain(error), true);
    } finally {
      controls.forEach(c => { c.disabled = false; });
    }
  });

  adjustTarget();
  refreshProjects();
})();
