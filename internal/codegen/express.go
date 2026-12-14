package codegen

import "fmt"

func expressArtifacts(kind Kind, d templateData) ([]artifact, error) {
	switch kind {
	case KindResource:
		return []artifact{
			{RelPath: fmt.Sprintf("src/types/%s.dto.ts", d.Kebab), Body: expressDTO},
			{RelPath: fmt.Sprintf("src/services/%s.service.ts", d.Kebab), Body: expressService},
			{RelPath: fmt.Sprintf("src/controllers/%s.controller.ts", d.Kebab), Body: expressController},
			{RelPath: fmt.Sprintf("src/routes/%s.routes.ts", d.Kebab), Body: expressRouter},
			{RelPath: fmt.Sprintf("src/routes/%s.routes.test.ts", d.Kebab), Body: expressTest, IsTest: true},
		}, nil
	case KindController:
		return []artifact{
			{RelPath: fmt.Sprintf("src/controllers/%s.controller.ts", d.Kebab), Body: expressStandaloneController},
		}, nil
	case KindService:
		return []artifact{
			{RelPath: fmt.Sprintf("src/services/%s.service.ts", d.Kebab), Body: expressService},
		}, nil
	case KindMiddleware:
		return []artifact{
			{RelPath: fmt.Sprintf("src/middleware/%s.middleware.ts", d.FileSlug), Body: expressMiddleware},
		}, nil
	case KindDecorator:
		return []artifact{
			{RelPath: fmt.Sprintf("src/utils/%s.helper.ts", d.FileSlug), Body: expressAsyncHelper},
		}, nil
	case KindFilter:
		return []artifact{
			{RelPath: fmt.Sprintf("src/middleware/%s.error.ts", d.FileSlug), Body: expressErrorHandler},
		}, nil
	case KindInterceptor:
		return []artifact{
			{RelPath: fmt.Sprintf("src/utils/%s.response.ts", d.FileSlug), Body: expressResponseEnvelope},
		}, nil
	case KindMapper:
		return []artifact{
			{RelPath: fmt.Sprintf("src/mappers/%s.mapper.ts", d.FileSlug), Body: expressMapper},
		}, nil
	case KindPipe:
		return []artifact{
			{RelPath: fmt.Sprintf("src/middleware/%s.validator.ts", d.FileSlug), Body: expressValidator},
		}, nil
	case KindPagination:
		return []artifact{
			{RelPath: "src/utils/pagination.ts", Body: expressPagination},
		}, nil
	case KindEntity:
		return []artifact{
			{RelPath: fmt.Sprintf("src/models/%s.model.ts", d.FileSlug), Body: expressEntity},
		}, nil
	case KindResolver:
		return []artifact{
			{RelPath: fmt.Sprintf("src/graphql/%s.resolver.ts", d.FileSlug), Body: expressResolver},
		}, nil
	case KindProto:
		return []artifact{
			{RelPath: fmt.Sprintf("proto/%s.proto", d.Kebab), Body: commonProto},
		}, nil
	case KindConsumer:
		body := expressKafkaConsumer
		if d.Project.MessageQueue == "rabbitmq" {
			body = expressRabbitConsumer
		}
		return []artifact{
			{RelPath: fmt.Sprintf("src/messaging/consumers/%s.consumer.ts", d.FileSlug), Body: body},
		}, nil
	case KindSchema:
		return []artifact{
			{RelPath: fmt.Sprintf("src/schemas/%s.schema.ts", d.FileSlug), Body: tsZodSchema},
		}, nil
	default:
		return nil, fmt.Errorf("unsupported kind %q", kind)
	}
}

const expressDTO = `export interface Create{{.Pascal}}Dto {
  name: string;
}

export interface Update{{.Pascal}}Dto {
  name?: string;
}
`

const expressService = `import { Create{{.Pascal}}Dto, Update{{.Pascal}}Dto } from '../types/{{.Kebab}}.dto';

export interface {{.Pascal}}Item {
  id: string;
  name: string;
}

const items: {{.Pascal}}Item[] = [];

export const {{.Camel}}Service = {
  create(dto: Create{{.Pascal}}Dto): {{.Pascal}}Item {
    const item: {{.Pascal}}Item = { id: String(Date.now()), name: dto.name };
    items.push(item);
    return item;
  },
  findAll(): {{.Pascal}}Item[] {
    return items;
  },
  findById(id: string): {{.Pascal}}Item | undefined {
    return items.find((i) => i.id === id);
  },
  update(id: string, dto: Update{{.Pascal}}Dto): {{.Pascal}}Item | undefined {
    const item = items.find((i) => i.id === id);
    if (!item) return undefined;
    if (dto.name !== undefined) item.name = dto.name;
    return item;
  },
  remove(id: string): boolean {
    const idx = items.findIndex((i) => i.id === id);
    if (idx === -1) return false;
    items.splice(idx, 1);
    return true;
  },
};
`

const expressController = `import { Request, Response } from 'express';
import { {{.Camel}}Service } from '../services/{{.Kebab}}.service';

export const {{.Camel}}Controller = {
  create(req: Request, res: Response): void {
    const item = {{.Camel}}Service.create(req.body);
    res.status(201).json(item);
  },
  findAll(_req: Request, res: Response): void {
    res.json({{.Camel}}Service.findAll());
  },
  findOne(req: Request, res: Response): void {
    const item = {{.Camel}}Service.findById(req.params.id);
    if (!item) {
      res.status(404).json({ error: '{{.Pascal}} not found' });
      return;
    }
    res.json(item);
  },
  update(req: Request, res: Response): void {
    const item = {{.Camel}}Service.update(req.params.id, req.body);
    if (!item) {
      res.status(404).json({ error: '{{.Pascal}} not found' });
      return;
    }
    res.json(item);
  },
  remove(req: Request, res: Response): void {
    if (!{{.Camel}}Service.remove(req.params.id)) {
      res.status(404).json({ error: '{{.Pascal}} not found' });
      return;
    }
    res.status(204).send();
  },
};
`

const expressStandaloneController = `import { Request, Response } from 'express';

export const {{.Camel}}Controller = {
  index(_req: Request, res: Response): void {
    res.json({ resource: '{{.Kebab}}' });
  },
};
`

const expressRouter = `import { Router } from 'express';
import { {{.Camel}}Controller } from '../controllers/{{.Kebab}}.controller';

export const {{.Camel}}Router = Router();

{{.Camel}}Router.post('/', {{.Camel}}Controller.create);
{{.Camel}}Router.get('/', {{.Camel}}Controller.findAll);
{{.Camel}}Router.get('/:id', {{.Camel}}Controller.findOne);
{{.Camel}}Router.patch('/:id', {{.Camel}}Controller.update);
{{.Camel}}Router.delete('/:id', {{.Camel}}Controller.remove);
`

const expressTest = `import { {{.Camel}}Service } from '../services/{{.Kebab}}.service';

describe('{{.Pascal}}Service', () => {
  it('creates and lists items', () => {
    const created = {{.Camel}}Service.create({ name: 'sample' });
    expect(created.name).toBe('sample');
    expect({{.Camel}}Service.findAll().length).toBeGreaterThan(0);
  });
});
`

const expressMiddleware = `import { NextFunction, Request, Response } from 'express';

export function {{.Camel}}Middleware(_req: Request, _res: Response, next: NextFunction): void {
  next();
}
`

const expressAsyncHelper = `import { NextFunction, Request, RequestHandler, Response } from 'express';

export const asyncHandler =
  (fn: (req: Request, res: Response, next: NextFunction) => Promise<unknown>): RequestHandler =>
  (req, res, next) => {
    Promise.resolve(fn(req, res, next)).catch(next);
  };
`

const expressErrorHandler = `import { NextFunction, Request, Response } from 'express';

export class AppError extends Error {
  constructor(
    public readonly statusCode: number,
    message: string,
  ) {
    super(message);
  }
}

export function {{.Camel}}ErrorHandler(err: unknown, _req: Request, res: Response, _next: NextFunction): void {
  if (err instanceof AppError) {
    res.status(err.statusCode).json({ error: err.message });
    return;
  }
  const message = err instanceof Error ? err.message : 'Internal server error';
  res.status(500).json({ error: message });
}
`

const expressResponseEnvelope = `import { Response } from 'express';

export function sendSuccess<T>(res: Response, data: T, status = 200): void {
  res.status(status).json({
    success: true,
    data,
    timestamp: new Date().toISOString(),
  });
}
`

const expressMapper = `export function to{{.Pascal}}Response<T extends Record<string, unknown>>(entity: T) {
  return {
    ...entity,
  };
}
`

const expressValidator = `import { NextFunction, Request, Response } from 'express';

export interface SchemaLike<T> {
  safeParse(input: unknown): { success: true; data: T } | { success: false; error: { flatten(): unknown } };
}

export function validateBody<T>(schema: SchemaLike<T>) {
  return (req: Request, res: Response, next: NextFunction): void => {
    const result = schema.safeParse(req.body);
    if (!result.success) {
      res.status(400).json({ error: 'Validation failed', details: result.error.flatten() });
      return;
    }
    req.body = result.data;
    next();
  };
}
`

const expressPagination = `export interface PaginationParams {
  page: number;
  limit: number;
  offset: number;
}

export function getPagination(query: Record<string, unknown>): PaginationParams {
  const page = Math.max(1, Number(query.page ?? 1) || 1);
  const limit = Math.min(100, Math.max(1, Number(query.limit ?? 20) || 20));
  return { page, limit, offset: (page - 1) * limit };
}
`

const expressEntity = `export interface {{.Pascal}}Model {
  id: string;
  createdAt: Date;
  updatedAt: Date;
}
`

const expressResolver = `export const {{.Camel}}Resolvers = {
  {{.Camel}}s: () => [],
  {{.Camel}}: ({ id }: { id: string }) => ({ id, name: '{{.Kebab}}' }),
};
`

const expressKafkaConsumer = `import { startKafkaConsumer } from '../kafka';

export async function register{{.Pascal}}Consumer() {
  await startKafkaConsumer('{{.Kebab}}.events', async (payload) => {
    console.log('[Kafka:{{.Kebab}}]', payload);
  });
}
`

const expressRabbitConsumer = `import { consumeEvents } from '../rabbitmq';

export async function register{{.Pascal}}Consumer() {
  await consumeEvents(async (payload) => {
    console.log('[RabbitMQ:{{.Kebab}}]', payload);
  }, '{{.Kebab}}.events');
}
`
