import {get, send} from './api.js';
import {createForm, readForm} from './form.js';
import {showPreview} from './preview.js';
import {renderMetrics} from './metrics.js';
import {renderTable} from './table.js';
import {renderArtifacts} from './exports.js';
import {showStatus} from './status.js';
import {bindImport} from './file-input.js';
import {applyMedia, readMedia} from './media-import.js';

let resetImport;
const element = id => document.getElementById(id);
const runButton = element('evaluate');
const resetButton = element('reset');
const edgeSampleButton = element('edge-sample');
const fields = element('fields');
const status = element('status');
let sample;
let formTemplate;
let running = false;

async function loadTemplate(data, label) {
  formTemplate = data;
  createForm(fields, data, (await get('/api/info')).fields);
  resetImport?.();
  showStatus(status, `${label}已载入，点击计算校样。`);
  await evaluate();
}

async function boot() {
  try {
    const info = await get('/api/info');
    element('title').textContent = info.name;
    element('description').textContent = info.description;
    sample = await get('/api/demo');
    formTemplate = sample;
    createForm(fields, sample, info.fields);
    resetButton.addEventListener('click', () => {
      if (running) return;
      formTemplate = sample;
      createForm(fields, sample, info.fields);
      resetImport();
      evaluate();
    });
    edgeSampleButton.addEventListener('click', async () => {
      if (running) return;
      try {
        const edgeSample = await get('/api/edge-demo');
        await loadTemplate(edgeSample, '斜放直边验收样例');
      } catch (error) {
        showStatus(status, error.message, true);
      }
    });
    element('form').addEventListener('submit', event => {
      event.preventDefault();
      evaluate();
    });
    resetImport = bindImport(
      element('media-file'), readMedia, data => applyMedia(fields, data),
      (message, error) => showStatus(status, message, error),
    );
    await evaluate();
  } catch (error) {
    showStatus(status, error.message, true);
  }
}

async function evaluate() {
  if (running) return;
  running = true;
  runButton.disabled = true;
  resetButton.disabled = true;
  edgeSampleButton.disabled = true;
  try {
    showStatus(status, '计算中…');
    const result = await send('/api/run', readForm(fields, formTemplate || sample));
    showPreview(element('preview'), result.preview);
    renderMetrics(element('metrics'), result.metrics);
    renderTable(element('evidence'), result.columns, result.rows);
    renderArtifacts(element('exports'), result.artifacts);
    showStatus(status, result.edge ? '直边标定校样已完成；请核对 SVG 叠加标记与下载产物。' : '校样已完成');
  } catch (error) {
    showStatus(status, error.message, true);
  } finally {
    runButton.disabled = false;
    resetButton.disabled = false;
    edgeSampleButton.disabled = false;
    running = false;
  }
}

boot();
