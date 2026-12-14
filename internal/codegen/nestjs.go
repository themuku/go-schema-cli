package codegen

import "fmt"

func nestArtifacts(kind Kind, d templateData) ([]artifact, error) {
	base := "src/" + d.Kebab
	switch kind {
	case KindResource:
		return []artifact{
			{RelPath: fmt.Sprintf("%s/dto/create-%s.dto.ts", base, d.Kebab), Body: nestCreateDTO},
			{RelPath: fmt.Sprintf("%s/dto/update-%s.dto.ts", base, d.Kebab), Body: nestUpdateDTO},
			{RelPath: fmt.Sprintf("%s/%s.service.ts", base, d.Kebab), Body: nestService},
			{RelPath: fmt.Sprintf("%s/%s.controller.ts", base, d.Kebab), Body: nestController},
			{RelPath: fmt.Sprintf("%s/%s.module.ts", base, d.Kebab), Body: nestModule},
			{RelPath: fmt.Sprintf("%s/%s.controller.spec.ts", base, d.Kebab), Body: nestSpec, IsTest: true},
		}, nil
	case KindController:
		return []artifact{
			{RelPath: fmt.Sprintf("%s/%s.controller.ts", base, d.Kebab), Body: nestStandaloneController},
			{RelPath: fmt.Sprintf("%s/%s.controller.spec.ts", base, d.Kebab), Body: nestSpec, IsTest: true},
		}, nil
	case KindService:
		return []artifact{
			{RelPath: fmt.Sprintf("%s/%s.service.ts", base, d.Kebab), Body: nestService},
		}, nil
	case KindMiddleware:
		return []artifact{
			{RelPath: fmt.Sprintf("src/common/middleware/%s.middleware.ts", d.FileSlug), Body: nestMiddleware},
		}, nil
	case KindDecorator:
		return []artifact{
			{RelPath: fmt.Sprintf("src/common/decorators/%s.decorator.ts", d.FileSlug), Body: nestDecorator},
		}, nil
	case KindFilter:
		return []artifact{
			{RelPath: fmt.Sprintf("src/common/filters/%s.filter.ts", d.FileSlug), Body: nestExceptionFilter},
		}, nil
	case KindInterceptor:
		return []artifact{
			{RelPath: fmt.Sprintf("src/common/interceptors/%s.interceptor.ts", d.FileSlug), Body: nestInterceptor},
		}, nil
	case KindMapper:
		return []artifact{
			{RelPath: fmt.Sprintf("src/common/mappers/%s.mapper.ts", d.FileSlug), Body: nestMapper},
		}, nil
	case KindPipe:
		return []artifact{
			{RelPath: fmt.Sprintf("src/common/pipes/%s.pipe.ts", d.FileSlug), Body: nestPipe},
		}, nil
	case KindPagination:
		return []artifact{
			{RelPath: "src/common/dto/pagination.dto.ts", Body: nestPagination},
		}, nil
	case KindEntity:
		return []artifact{
			{RelPath: fmt.Sprintf("src/%s/entities/%s.entity.ts", d.FileSlug, d.FileSlug), Body: nestEntity},
		}, nil
	case KindResolver:
		return []artifact{
			{RelPath: fmt.Sprintf("src/%s/%s.resolver.ts", d.FileSlug, d.FileSlug), Body: nestResolver},
		}, nil
	case KindProto:
		return []artifact{
			{RelPath: fmt.Sprintf("proto/%s.proto", d.Kebab), Body: commonProto},
			{RelPath: fmt.Sprintf("src/%s/%s.grpc.controller.ts", d.FileSlug, d.FileSlug), Body: nestGrpcController},
		}, nil
	case KindConsumer:
		body := nestKafkaConsumer
		if d.Project.MessageQueue == "rabbitmq" {
			body = nestRabbitConsumer
		}
		return []artifact{
			{RelPath: fmt.Sprintf("src/messaging/consumers/%s.consumer.ts", d.FileSlug), Body: body},
		}, nil
	case KindSchema:
		return []artifact{
			{RelPath: fmt.Sprintf("src/%s/schemas/%s.schema.ts", d.FileSlug, d.FileSlug), Body: tsZodSchema},
		}, nil
	default:
		return nil, fmt.Errorf("unsupported kind %q", kind)
	}
}

const nestCreateDTO = `export class Create{{.Pascal}}Dto {
  name!: string;
}
`

const nestUpdateDTO = `import { Create{{.Pascal}}Dto } from './create-{{.Kebab}}.dto';

export class Update{{.Pascal}}Dto implements Partial<Create{{.Pascal}}Dto> {
  name?: string;
}
`

const nestService = `import { Injectable, NotFoundException } from '@nestjs/common';
import { Create{{.Pascal}}Dto } from './dto/create-{{.Kebab}}.dto';
import { Update{{.Pascal}}Dto } from './dto/update-{{.Kebab}}.dto';

export interface {{.Pascal}}Item {
  id: string;
  name: string;
}

@Injectable()
export class {{.Pascal}}Service {
  private readonly items: {{.Pascal}}Item[] = [];

  create(dto: Create{{.Pascal}}Dto): {{.Pascal}}Item {
    const item: {{.Pascal}}Item = { id: String(Date.now()), name: dto.name };
    this.items.push(item);
    return item;
  }

  findAll(): {{.Pascal}}Item[] {
    return this.items;
  }

  findOne(id: string): {{.Pascal}}Item {
    const item = this.items.find((i) => i.id === id);
    if (!item) throw new NotFoundException('{{.Pascal}} not found');
    return item;
  }

  update(id: string, dto: Update{{.Pascal}}Dto): {{.Pascal}}Item {
    const item = this.findOne(id);
    if (dto.name !== undefined) item.name = dto.name;
    return item;
  }

  remove(id: string): { deleted: boolean } {
    const idx = this.items.findIndex((i) => i.id === id);
    if (idx === -1) throw new NotFoundException('{{.Pascal}} not found');
    this.items.splice(idx, 1);
    return { deleted: true };
  }
}
`

const nestController = `import { Body, Controller, Delete, Get, Param, Patch, Post } from '@nestjs/common';
import { {{.Pascal}}Service } from './{{.Kebab}}.service';
import { Create{{.Pascal}}Dto } from './dto/create-{{.Kebab}}.dto';
import { Update{{.Pascal}}Dto } from './dto/update-{{.Kebab}}.dto';

@Controller('{{.Kebab}}')
export class {{.Pascal}}Controller {
  constructor(private readonly {{.Camel}}Service: {{.Pascal}}Service) {}

  @Post()
  create(@Body() dto: Create{{.Pascal}}Dto) {
    return this.{{.Camel}}Service.create(dto);
  }

  @Get()
  findAll() {
    return this.{{.Camel}}Service.findAll();
  }

  @Get(':id')
  findOne(@Param('id') id: string) {
    return this.{{.Camel}}Service.findOne(id);
  }

  @Patch(':id')
  update(@Param('id') id: string, @Body() dto: Update{{.Pascal}}Dto) {
    return this.{{.Camel}}Service.update(id, dto);
  }

  @Delete(':id')
  remove(@Param('id') id: string) {
    return this.{{.Camel}}Service.remove(id);
  }
}
`

const nestStandaloneController = `import { Controller, Get } from '@nestjs/common';

@Controller('{{.Kebab}}')
export class {{.Pascal}}Controller {
  @Get()
  findAll() {
    return { resource: '{{.Kebab}}' };
  }
}
`

const nestModule = `import { Module } from '@nestjs/common';
import { {{.Pascal}}Controller } from './{{.Kebab}}.controller';
import { {{.Pascal}}Service } from './{{.Kebab}}.service';

@Module({
  controllers: [{{.Pascal}}Controller],
  providers: [{{.Pascal}}Service],
  exports: [{{.Pascal}}Service],
})
export class {{.Pascal}}Module {}
`

const nestSpec = `import { {{.Pascal}}Controller } from './{{.Kebab}}.controller';
import { {{.Pascal}}Service } from './{{.Kebab}}.service';

describe('{{.Pascal}}Controller', () => {
  it('should be defined', () => {
    const service = new {{.Pascal}}Service();
    const controller = new {{.Pascal}}Controller(service);
    expect(controller).toBeDefined();
  });
});
`

const nestMiddleware = `import { Injectable, NestMiddleware } from '@nestjs/common';
import { NextFunction, Request, Response } from 'express';

@Injectable()
export class {{.Pascal}}Middleware implements NestMiddleware {
  use(_req: Request, _res: Response, next: NextFunction): void {
    next();
  }
}
`

const nestDecorator = `import { createParamDecorator, ExecutionContext } from '@nestjs/common';

export const {{.Pascal}} = createParamDecorator(
  (data: string | undefined, ctx: ExecutionContext) => {
    const request = ctx.switchToHttp().getRequest();
    const user = request.user;
    return data ? user?.[data] : user;
  },
);
`

const nestExceptionFilter = `import {
  ArgumentsHost,
  Catch,
  ExceptionFilter,
  HttpException,
  HttpStatus,
} from '@nestjs/common';
import { Request, Response } from 'express';

@Catch()
export class {{.Pascal}}Filter implements ExceptionFilter {
  catch(exception: unknown, host: ArgumentsHost): void {
    const ctx = host.switchToHttp();
    const response = ctx.getResponse<Response>();
    const request = ctx.getRequest<Request>();

    const status =
      exception instanceof HttpException
        ? exception.getStatus()
        : HttpStatus.INTERNAL_SERVER_ERROR;

    const message =
      exception instanceof HttpException
        ? exception.getResponse()
        : 'Internal server error';

    response.status(status).json({
      statusCode: status,
      path: request.url,
      timestamp: new Date().toISOString(),
      message,
    });
  }
}
`

const nestInterceptor = `import {
  CallHandler,
  ExecutionContext,
  Injectable,
  NestInterceptor,
} from '@nestjs/common';
import { Observable } from 'rxjs';
import { map } from 'rxjs/operators';

export interface WrappedResponse<T> {
  success: boolean;
  data: T;
  timestamp: string;
}

@Injectable()
export class {{.Pascal}}Interceptor<T> implements NestInterceptor<T, WrappedResponse<T>> {
  intercept(_context: ExecutionContext, next: CallHandler<T>): Observable<WrappedResponse<T>> {
    return next.handle().pipe(
      map((data) => ({
        success: true,
        data,
        timestamp: new Date().toISOString(),
      })),
    );
  }
}
`

const nestMapper = `export class {{.Pascal}}Mapper {
  static toResponse<T extends Record<string, unknown>>(entity: T) {
    return {
      ...entity,
    };
  }

  static toResponseList<T extends Record<string, unknown>>(entities: T[]) {
    return entities.map((e) => this.toResponse(e));
  }
}
`

const nestPipe = `import { ArgumentMetadata, BadRequestException, Injectable, PipeTransform } from '@nestjs/common';

@Injectable()
export class {{.Pascal}}Pipe implements PipeTransform {
  transform(value: unknown, _metadata: ArgumentMetadata) {
    if (value === undefined || value === null) {
      throw new BadRequestException('Validation failed: value is required');
    }
    return value;
  }
}
`

const nestPagination = `export class PaginationDto {
  page = 1;
  limit = 20;

  get skip(): number {
    return (this.page - 1) * this.limit;
  }
}

export interface PaginatedResponse<T> {
  items: T[];
  total: number;
  page: number;
  limit: number;
}
`

const nestEntity = `import { CreateDateColumn, Entity, PrimaryGeneratedColumn, UpdateDateColumn } from 'typeorm';

@Entity('{{.Kebab}}')
export class {{.Pascal}}Entity {
  @PrimaryGeneratedColumn('uuid')
  id!: string;

  @CreateDateColumn()
  createdAt!: Date;

  @UpdateDateColumn()
  updatedAt!: Date;
}
`

const nestResolver = `import { Args, Field, ID, ObjectType, Query, Resolver } from '@nestjs/graphql';

@ObjectType()
export class {{.Pascal}}Type {
  @Field(() => ID)
  id!: string;

  @Field()
  name!: string;
}

@Resolver(() => {{.Pascal}}Type)
export class {{.Pascal}}Resolver {
  @Query(() => [{{.Pascal}}Type])
  {{.Camel}}s(): {{.Pascal}}Type[] {
    return [];
  }

  @Query(() => {{.Pascal}}Type, { nullable: true })
  {{.Camel}}(@Args('id') _id: string): {{.Pascal}}Type | null {
    return null;
  }
}
`

const commonProto = `syntax = "proto3";

package {{.Kebab}}.v1;

option go_package = "{{.GoModule}}/proto;proto";
option java_multiple_files = true;
option java_package = "{{.JavaPackage}}.proto";

service {{.Pascal}}Service {
  rpc Get{{.Pascal}} (Get{{.Pascal}}Request) returns ({{.Pascal}}Reply);
}

message Get{{.Pascal}}Request {
  string id = 1;
}

message {{.Pascal}}Reply {
  string id = 1;
  string name = 2;
}
`

const nestGrpcController = `import { Controller } from '@nestjs/common';
import { GrpcMethod } from '@nestjs/microservices';

@Controller()
export class {{.Pascal}}GrpcController {
  @GrpcMethod('{{.Pascal}}Service', 'Get{{.Pascal}}')
  get{{.Pascal}}(data: { id: string }) {
    return { id: data.id, name: '{{.Kebab}}' };
  }
}
`

const nestKafkaConsumer = `import { Injectable, OnModuleInit } from '@nestjs/common';
import { KafkaService } from '../kafka.service';

@Injectable()
export class {{.Pascal}}Consumer implements OnModuleInit {
  constructor(private readonly kafka: KafkaService) {}

  async onModuleInit() {
    await this.kafka.subscribe('{{.Kebab}}.events', async (payload) => {
      console.log('[Kafka:{{.Kebab}}]', payload);
    });
  }
}
`

const nestRabbitConsumer = `import { Injectable, OnModuleInit } from '@nestjs/common';
import { RabbitMQService } from '../rabbitmq.service';

@Injectable()
export class {{.Pascal}}Consumer implements OnModuleInit {
  constructor(private readonly rabbit: RabbitMQService) {}

  async onModuleInit() {
    await this.rabbit.consume(async (payload) => {
      console.log('[RabbitMQ:{{.Kebab}}]', payload);
    }, '{{.Kebab}}.events');
  }
}
`

const tsZodSchema = `import { z } from 'zod';

export const create{{.Pascal}}Schema = z.object({
  name: z.string().min(1).max(120),
});

export const update{{.Pascal}}Schema = create{{.Pascal}}Schema.partial();

export type Create{{.Pascal}}Input = z.infer<typeof create{{.Pascal}}Schema>;
export type Update{{.Pascal}}Input = z.infer<typeof update{{.Pascal}}Schema>;
`
