import { vi } from 'vitest';
import {
  handleDemoAgentRequest,
  type DemoAgentEnv,
  type WorkersAiBinding,
} from '../../../functions/demo-agent';
import { MCP_TOOL_DEFINITIONS } from './catalog';

const TOOLS_PAYLOAD = MCP_TOOL_DEFINITIONS.map((t) => ({
  name: t.name,
  description: t.description,
  parameters: t.parameters,
}));

function crearRequest(
  body: unknown,
  opciones: { method?: string; origin?: string | null; ip?: string; url?: string } = {},
): Request {
  const headers = new Headers({ 'Content-Type': 'application/json' });
  if (opciones.origin !== null) {
    headers.set('Origin', opciones.origin ?? 'https://cassandra-demo.pages.dev');
  }
  if (opciones.ip) headers.set('CF-Connecting-IP', opciones.ip);
  const method = opciones.method ?? 'POST';
  return new Request(opciones.url ?? 'https://cassandra-demo.pages.dev/demo-agent', {
    method,
    headers,
    body: method === 'POST' ? (typeof body === 'string' ? body : JSON.stringify(body)) : undefined,
  });
}

describe('Cloudflare Pages Function /demo-agent', () => {
  it('rechaza métodos distintos de POST, orígenes no permitidos y herramientas desconocidas', async () => {
    const store = new Map<string, number[]>();

    const rGet = await handleDemoAgentRequest(
      crearRequest({}, { method: 'GET' }),
      {},
      { rateStore: store },
    );
    expect(rGet.status).toBe(405);

    const rOrigin = await handleDemoAgentRequest(
      crearRequest(
        { messages: [{ role: 'user', content: 'hola' }], tools: TOOLS_PAYLOAD },
        { origin: 'https://evil.example' },
      ),
      {},
      { rateStore: store },
    );
    expect(rOrigin.status).toBe(403);

    const rTool = await handleDemoAgentRequest(
      crearRequest({
        messages: [{ role: 'user', content: 'hola' }],
        tools: [{ name: 'shell_exec', description: 'no', parameters: { type: 'object' } }],
      }),
      {},
      { rateStore: store },
    );
    expect(rTool.status).toBe(400);

    const rBig = await handleDemoAgentRequest(
      crearRequest('x'.repeat(70 * 1024)),
      {},
      { rateStore: store },
    );
    expect(rBig.status).toBe(413);
  });

  it('permite peticiones same-origin desde dominio propio (demo-cassandra.soteiro.dev) y bloquea cross-origin', async () => {
    const store = new Map<string, number[]>();
    const aiMock: WorkersAiBinding = {
      run: vi.fn(async () => ({ response: 'Hola desde dominio propio.' })),
    };

    const rSame = await handleDemoAgentRequest(
      crearRequest(
        { messages: [{ role: 'user', content: 'hola' }], tools: TOOLS_PAYLOAD },
        {
          url: 'https://demo-cassandra.soteiro.dev/demo-agent',
          origin: 'https://demo-cassandra.soteiro.dev',
        },
      ),
      { AI: aiMock },
      { rateStore: store },
    );
    expect(rSame.status).toBe(200);

    const rCross = await handleDemoAgentRequest(
      crearRequest(
        { messages: [{ role: 'user', content: 'hola' }], tools: TOOLS_PAYLOAD },
        {
          url: 'https://demo-cassandra.soteiro.dev/demo-agent',
          origin: 'https://otro-sitio.example',
        },
      ),
      { AI: aiMock },
      { rateStore: store },
    );
    expect(rCross.status).toBe(403);
  });

  it('usa Gemini Flash como proveedor principal, limpia additionalProperties y agrupa tool responses', async () => {
    const store = new Map<string, number[]>();
    let capturedUrl = '';
    let capturedHeaders: HeadersInit | undefined;
    let capturedBody: Record<string, unknown> = {};

    const fetchMock = vi.fn(async (input: string | URL | Request, init?: RequestInit) => {
      capturedUrl = String(input);
      capturedHeaders = init?.headers;
      capturedBody = JSON.parse(String(init?.body)) as Record<string, unknown>;
      return new Response(
        JSON.stringify({
          candidates: [
            {
              content: {
                parts: [
                  { text: 'Consulto el contexto del proyecto.' },
                  { functionCall: { name: 'obtener_contexto', args: { proyecto_id: 1 } } },
                ],
              },
            },
          ],
        }),
        { status: 200, headers: { 'Content-Type': 'application/json' } },
      );
    });

    const req = crearRequest(
      {
        today: '2026-12-16',
        timezone: 'America/Santiago',
        projects: [{ id: 165, nombre: 'Taller de fotografía', estado: 'En Proceso' }],
        messages: [
          { role: 'user', content: 'Resume mis proyectos' },
          {
            role: 'assistant',
            content: '',
            tool_calls: [
              { id: 'c1', name: 'listar_proyectos', args: {} },
              { id: 'c2', name: 'ver_disponibilidad', args: {} },
            ],
          },
          {
            role: 'tool',
            tool_call_id: 'c1',
            tool_name: 'listar_proyectos',
            content: '{"proyectos":[]}',
          },
          {
            role: 'tool',
            tool_call_id: 'c2',
            tool_name: 'ver_disponibilidad',
            content: '{"huecos":[]}',
          },
        ],
        tools: TOOLS_PAYLOAD,
      },
      { origin: 'https://pr-42.cassandra-demo.pages.dev' },
    );

    const env: DemoAgentEnv = { GEMINI_API_KEY: 'test-key-123' };
    const res = await handleDemoAgentRequest(req, env, {
      fetchFn: fetchMock as unknown as typeof fetch,
      nowFn: () => 1_700_000_000_000,
      rateStore: store,
    });

    expect(res.status).toBe(200);
    expect(capturedUrl).not.toContain('test-key-123');
    expect((capturedHeaders as Record<string, string>)['x-goog-api-key']).toBe('test-key-123');
    expect(JSON.stringify(capturedBody['tools'])).not.toContain('additionalProperties');

    // Gemini rechaza parameters: { type: 'object', properties: {} } -> listar_proyectos omite parameters.
    const decls = (
      capturedBody['tools'] as { functionDeclarations: Record<string, unknown>[] }[]
    )[0].functionDeclarations;
    const listarDecl = decls.find((d) => d['name'] === 'listar_proyectos')!;
    expect('parameters' in listarDecl).toBe(false);

    // El system prompt incluye la skill operativa y el catálogo de proyectos con sus IDs reales.
    const sysText = (capturedBody['systemInstruction'] as { parts: { text: string }[] }).parts[0]
      .text;
    expect(sysText).toContain('Skill operativa cassandra-memory');
    expect(sysText).toContain('id=165: Taller de fotografía');

    // Los dos mensajes tool consecutivos se agrupan en un solo turno user para Gemini.
    const contents = capturedBody['contents'] as { role: string; parts: unknown[] }[];
    expect(contents).toHaveLength(3);
    expect(contents[2].role).toBe('user');
    expect(contents[2].parts).toHaveLength(2);

    const body = (await res.json()) as {
      provider: string;
      fallback_used: boolean;
      message: string;
      tool_calls: { name: string; args: Record<string, unknown> }[];
    };
    expect(body.provider).toBe('gemini');
    expect(body.fallback_used).toBe(false);
    expect(body.message).toContain('Consulto el contexto');
    expect(body.tool_calls).toHaveLength(1);
    expect(body.tool_calls[0].name).toBe('obtener_contexto');
  });

  it('usa gemini-3.5-flash-lite por defecto y conserva thoughtSignature de ida y vuelta', async () => {
    let capturedUrl = '';
    let capturedBody: Record<string, unknown> = {};
    const fetchMock = vi.fn(async (input: string | URL | Request, init?: RequestInit) => {
      capturedUrl = String(input);
      capturedBody = JSON.parse(String(init?.body)) as Record<string, unknown>;
      return new Response(
        JSON.stringify({
          candidates: [
            {
              content: {
                parts: [
                  {
                    functionCall: { name: 'buscar_memoria', args: { proyecto_id: 1, q: 'x' } },
                    thoughtSignature: 'firma-nueva',
                  },
                ],
              },
            },
          ],
        }),
        { status: 200, headers: { 'Content-Type': 'application/json' } },
      );
    });

    const req = crearRequest({
      messages: [
        { role: 'user', content: 'Retoma el proyecto' },
        {
          role: 'assistant',
          content: '',
          tool_calls: [
            {
              id: 'c1',
              name: 'obtener_contexto',
              args: { proyecto_id: 1 },
              thought_signature: 'firma-previa',
            },
          ],
        },
        { role: 'tool', tool_call_id: 'c1', tool_name: 'obtener_contexto', content: '{}' },
      ],
      tools: TOOLS_PAYLOAD,
    });

    const res = await handleDemoAgentRequest(
      req,
      { GEMINI_API_KEY: 'test-key-123' },
      {
        fetchFn: fetchMock as unknown as typeof fetch,
        nowFn: () => 1_700_000_000_000,
        rateStore: new Map(),
      },
    );

    expect(res.status).toBe(200);
    expect(capturedUrl).toContain('/models/gemini-3.5-flash-lite:generateContent');

    // La firma recibida del cliente vuelve a Gemini junto a su functionCall.
    const contents = capturedBody['contents'] as {
      role: string;
      parts: Record<string, unknown>[];
    }[];
    expect(contents[1].role).toBe('model');
    expect(contents[1].parts[0]['thoughtSignature']).toBe('firma-previa');

    // La firma nueva de Gemini se entrega al cliente para el siguiente turno.
    const body = (await res.json()) as {
      tool_calls: { name: string; thought_signature?: string }[];
    };
    expect(body.tool_calls[0].name).toBe('buscar_memoria');
    expect(body.tool_calls[0].thought_signature).toBe('firma-nueva');
  });

  it('hace fallback automático a Cloudflare Workers AI cuando Gemini falla o devuelve 429', async () => {
    const store = new Map<string, number[]>();
    const fetchMock = vi.fn(async () => new Response('Rate limited', { status: 429 }));
    const aiMock: WorkersAiBinding = {
      run: vi.fn(async () => ({
        choices: [
          {
            message: {
              content: 'Revisando disponibilidad en tus calendarios.',
              tool_calls: [
                {
                  id: 'cf-call-1',
                  function: {
                    name: 'ver_disponibilidad',
                    arguments: JSON.stringify({ desde: '2026-12-16', hasta: '2026-12-23' }),
                  },
                },
              ],
            },
          },
        ],
      })),
    };

    const req = crearRequest({
      messages: [{ role: 'user', content: 'Planifica mi semana' }],
      tools: TOOLS_PAYLOAD,
    });

    const res = await handleDemoAgentRequest(
      req,
      { GEMINI_API_KEY: 'key', AI: aiMock },
      { fetchFn: fetchMock as unknown as typeof fetch, rateStore: store },
    );

    expect(res.status).toBe(200);
    const body = (await res.json()) as {
      provider: string;
      fallback_used: boolean;
      notice: string;
      tool_calls: { name: string; args: Record<string, unknown> }[];
    };
    expect(body.provider).toBe('cloudflare');
    expect(body.fallback_used).toBe(true);
    expect(body.notice).toContain('Cloudflare Workers AI');
    expect(body.tool_calls[0]).toMatchObject({
      name: 'ver_disponibilidad',
      args: { desde: '2026-12-16', hasta: '2026-12-23' },
    });
  });

  it('devuelve 503 cuando ni Gemini ni Workers AI están disponibles para activar escenarios guiados', async () => {
    const store = new Map<string, number[]>();
    const fetchMock = vi.fn(async () => new Response('Unavailable', { status: 503 }));
    const aiMock: WorkersAiBinding = {
      run: vi.fn(async () => {
        throw new Error('Workers AI saturated');
      }),
    };

    const res = await handleDemoAgentRequest(
      crearRequest({ messages: [{ role: 'user', content: 'hola' }], tools: TOOLS_PAYLOAD }),
      { GEMINI_API_KEY: 'key', AI: aiMock },
      { fetchFn: fetchMock as unknown as typeof fetch, rateStore: store },
    );

    expect(res.status).toBe(503);
    const body = (await res.json()) as { fallback_guided: boolean; error: string };
    expect(body.fallback_guided).toBe(true);
    expect(body.error).toContain('no están disponibles');
  });

  it('aplica rate-limit por IP y responde 429 con Retry-After', async () => {
    const store = new Map<string, number[]>();
    const now = 1_700_000_000_000;
    // Simular 20 peticiones ya consumidas dentro de la ventana actual.
    store.set(
      '203.0.113.10',
      Array.from({ length: 20 }, () => now - 1000),
    );

    const res = await handleDemoAgentRequest(
      crearRequest(
        { messages: [{ role: 'user', content: 'hola' }], tools: TOOLS_PAYLOAD },
        { ip: '203.0.113.10' },
      ),
      {},
      { nowFn: () => now, rateStore: store },
    );

    expect(res.status).toBe(429);
    expect(Number(res.headers.get('Retry-After'))).toBeGreaterThan(0);
  });
});
