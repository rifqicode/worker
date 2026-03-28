const fs = require('fs');
const path = require('path');

const swaggerPath = path.join(__dirname, 'swagger.json');
const outputPath = path.join(__dirname, 'insomnia-export.json');

const spec = JSON.parse(fs.readFileSync(swaggerPath, 'utf8'));

const now = new Date().toISOString();
const workspaceId = 'wrk_worker_controller';
const envId = 'env_worker_controller_base';

const resources = [];

resources.push({
  _id: workspaceId,
  _type: 'workspace',
  name: spec.info?.title || 'API Workspace',
  description: spec.info?.description || '',
  scope: 'collection',
});

resources.push({
  _id: envId,
  _type: 'environment',
  parentId: workspaceId,
  name: 'Base Environment',
  data: {
    base_url: 'http://localhost:8080' + (spec.basePath || ''),
    bearer_token: '',
  },
});

const defs = spec.definitions || {};

function buildBodyFromSchema(schema, visited = new Set()) {
  if (!schema) return {};

  if (schema.$ref) {
    const refKey = schema.$ref.replace('#/definitions/', '');
    if (visited.has(refKey)) return {};
    visited.add(refKey);
    return buildBodyFromSchema(defs[refKey], visited);
  }

  if (schema.type === 'object' || schema.properties) {
    const out = {};
    const props = schema.properties || {};
    const required = new Set(schema.required || []);
    for (const [name, prop] of Object.entries(props)) {
      if (!required.has(name)) continue;
      out[name] = sampleValue(prop, visited);
    }
    return out;
  }

  return {};
}

function sampleValue(schema, visited) {
  if (!schema) return '';
  if (schema.$ref) return buildBodyFromSchema(schema, visited);
  if (schema.enum && schema.enum.length > 0) return schema.enum[0];
  switch (schema.type) {
    case 'integer':
    case 'number':
      return 0;
    case 'boolean':
      return false;
    case 'array':
      return [];
    case 'object':
      return buildBodyFromSchema(schema, visited);
    case 'string':
    default:
      if (schema.format === 'email') return 'user@example.com';
      return '';
  }
}

function normalizePath(p) {
  return p.replace(/\{([^}]+)\}/g, '{{ $1 }}');
}

function hasBearerSecurity(op) {
  if (!op) return false;
  if (Array.isArray(op.security)) {
    return op.security.some((s) => Object.prototype.hasOwnProperty.call(s, 'BearerAuth'));
  }
  const params = op.parameters || [];
  return params.some((p) => p.in === 'header' && p.name.toLowerCase() === 'authorization');
}

const methodOrder = ['get', 'post', 'put', 'patch', 'delete', 'head', 'options'];
const tagToGroupId = {};

for (const [routePath, pathItem] of Object.entries(spec.paths || {})) {
  for (const method of methodOrder) {
    const op = pathItem[method];
    if (!op) continue;

    const tag = (op.tags && op.tags[0]) || 'default';
    if (!tagToGroupId[tag]) {
      const groupId = `fld_${tag.replace(/[^a-zA-Z0-9]/g, '_')}`;
      tagToGroupId[tag] = groupId;
      resources.push({
        _id: groupId,
        _type: 'request_group',
        parentId: workspaceId,
        name: tag,
      });
    }

    const reqId = `req_${method}_${routePath.replace(/[^a-zA-Z0-9]/g, '_')}`;
    const parameters = op.parameters || [];

    const headers = [];
    const query = [];

    let bodyText = '';
    let mimeType = 'application/json';

    for (const p of parameters) {
      if (p.in === 'header') {
        if (p.name.toLowerCase() === 'authorization') continue;
        headers.push({ name: p.name, value: p.default || '', disabled: false });
      }
      if (p.in === 'query') {
        query.push({ name: p.name, value: '', disabled: !p.required });
      }
      if (p.in === 'body') {
        const body = buildBodyFromSchema(p.schema);
        bodyText = JSON.stringify(body, null, 2);
      }
    }

    if (bodyText) {
      headers.push({ name: 'Content-Type', value: 'application/json', disabled: false });
    } else {
      mimeType = '';
    }

    const req = {
      _id: reqId,
      _type: 'request',
      parentId: tagToGroupId[tag],
      name: op.summary || `${method.toUpperCase()} ${routePath}`,
      method: method.toUpperCase(),
      url: `{{ _.base_url }}${normalizePath(routePath)}`,
      parameters: query,
      headers,
      authentication: hasBearerSecurity(op)
        ? { type: 'bearer', token: '{{ _.bearer_token }}', prefix: 'Bearer' }
        : {},
      body: bodyText
        ? { mimeType, text: bodyText }
        : {},
      settingStoreCookies: true,
      settingSendCookies: true,
      settingDisableRenderRequestBody: false,
      settingEncodeUrl: true,
      settingRebuildPath: true,
      settingFollowRedirects: 'global',
    };

    resources.push(req);
  }
}

const exportDoc = {
  _type: 'export',
  __export_format: 4,
  __export_date: now,
  __export_source: 'github.copilot.swagger-to-insomnia',
  resources,
};

fs.writeFileSync(outputPath, JSON.stringify(exportDoc, null, 2) + '\n', 'utf8');
console.log(`Generated ${outputPath}`);
