package codegen

import "fmt"

func springArtifacts(kind Kind, d templateData) ([]artifact, error) {
	mainBase := "src/main/java/" + d.Project.JavaPackagePath()
	testBase := "src/test/java/" + d.Project.JavaPackagePath()
	switch kind {
	case KindResource:
		return []artifact{
			{RelPath: fmt.Sprintf("%s/dto/%sDto.java", mainBase, d.Pascal), Body: springDTO},
			{RelPath: fmt.Sprintf("%s/service/%sService.java", mainBase, d.Pascal), Body: springService},
			{RelPath: fmt.Sprintf("%s/controller/%sController.java", mainBase, d.Pascal), Body: springController},
			{RelPath: fmt.Sprintf("%s/controller/%sControllerTest.java", testBase, d.Pascal), Body: springTest, IsTest: true},
		}, nil
	case KindController:
		return []artifact{
			{RelPath: fmt.Sprintf("%s/controller/%sController.java", mainBase, d.Pascal), Body: springStandaloneController},
			{RelPath: fmt.Sprintf("%s/controller/%sControllerTest.java", testBase, d.Pascal), Body: springTest, IsTest: true},
		}, nil
	case KindService:
		return []artifact{
			{RelPath: fmt.Sprintf("%s/service/%sService.java", mainBase, d.Pascal), Body: springService},
		}, nil
	case KindMiddleware:
		return []artifact{
			{RelPath: fmt.Sprintf("%s/filter/%sFilter.java", mainBase, d.Pascal), Body: springFilter},
		}, nil
	case KindDecorator:
		return []artifact{
			{RelPath: fmt.Sprintf("%s/annotation/%s.java", mainBase, d.Pascal), Body: springAnnotation},
		}, nil
	case KindFilter:
		return []artifact{
			{RelPath: fmt.Sprintf("%s/exception/GlobalExceptionHandler.java", mainBase), Body: springExceptionHandler},
			{RelPath: fmt.Sprintf("%s/exception/ResourceNotFoundException.java", mainBase), Body: springNotFoundException},
		}, nil
	case KindInterceptor:
		return []artifact{
			{RelPath: fmt.Sprintf("%s/interceptor/%sInterceptor.java", mainBase, d.Pascal), Body: springInterceptor},
		}, nil
	case KindMapper:
		body := springMapStructMapper
		if d.Style.Mapper == "manual" {
			body = springManualMapper
		}
		return []artifact{
			{RelPath: fmt.Sprintf("%s/mapper/%sMapper.java", mainBase, d.Pascal), Body: body},
		}, nil
	case KindPipe:
		return []artifact{
			{RelPath: fmt.Sprintf("%s/validation/%sValidator.java", mainBase, d.Pascal), Body: springValidator},
		}, nil
	case KindPagination:
		return []artifact{
			{RelPath: fmt.Sprintf("%s/dto/PageResponse.java", mainBase), Body: springPagination},
		}, nil
	case KindEntity:
		return []artifact{
			{RelPath: fmt.Sprintf("%s/entity/%sEntity.java", mainBase, d.Pascal), Body: springEntity},
		}, nil
	case KindResolver:
		return []artifact{
			{RelPath: fmt.Sprintf("%s/controller/%sGraphqlController.java", mainBase, d.Pascal), Body: springGraphqlController},
		}, nil
	case KindProto:
		return []artifact{
			{RelPath: fmt.Sprintf("src/main/proto/%s.proto", d.Kebab), Body: commonProto},
		}, nil
	case KindConsumer:
		body := springKafkaConsumer
		if d.Project.MessageQueue == "rabbitmq" {
			body = springRabbitConsumer
		}
		return []artifact{
			{RelPath: fmt.Sprintf("%s/messaging/%sConsumer.java", mainBase, d.Pascal), Body: body},
		}, nil
	case KindSchema:
		return []artifact{
			{RelPath: fmt.Sprintf("%s/dto/Create%sRequest.java", mainBase, d.Pascal), Body: springValidationRecord},
		}, nil
	default:
		return nil, fmt.Errorf("unsupported kind %q", kind)
	}
}

const springDTO = `package {{.JavaPackage}}.dto;

public record {{.Pascal}}Dto(String id, String name) {}
`

const springService = `package {{.JavaPackage}}.service;

import {{.JavaPackage}}.dto.{{.Pascal}}Dto;
import org.springframework.stereotype.Service;

import java.util.ArrayList;
import java.util.List;
import java.util.UUID;

@Service
public class {{.Pascal}}Service {
    private final List<{{.Pascal}}Dto> items = new ArrayList<>();

    public {{.Pascal}}Dto create(String name) {
        {{.Pascal}}Dto item = new {{.Pascal}}Dto(UUID.randomUUID().toString(), name);
        items.add(item);
        return item;
    }

    public List<{{.Pascal}}Dto> findAll() {
        return List.copyOf(items);
    }

    public boolean delete(String id) {
        return items.removeIf(item -> item.id().equals(id));
    }
}
`

const springController = `package {{.JavaPackage}}.controller;

import {{.JavaPackage}}.dto.{{.Pascal}}Dto;
import {{.JavaPackage}}.service.{{.Pascal}}Service;
import org.springframework.http.HttpStatus;
import org.springframework.web.bind.annotation.*;

import java.util.List;

@RestController
@RequestMapping("/{{.Kebab}}")
public class {{.Pascal}}Controller {
    private final {{.Pascal}}Service service;

    public {{.Pascal}}Controller({{.Pascal}}Service service) {
        this.service = service;
    }

    @PostMapping
    @ResponseStatus(HttpStatus.CREATED)
    public {{.Pascal}}Dto create(@RequestBody {{.Pascal}}Dto body) {
        return service.create(body.name());
    }

    @GetMapping
    public List<{{.Pascal}}Dto> findAll() {
        return service.findAll();
    }

    @DeleteMapping("/{id}")
    @ResponseStatus(HttpStatus.NO_CONTENT)
    public void delete(@PathVariable String id) {
        service.delete(id);
    }
}
`

const springStandaloneController = `package {{.JavaPackage}}.controller;

import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

import java.util.Map;

@RestController
@RequestMapping("/{{.Kebab}}")
public class {{.Pascal}}Controller {
    @GetMapping
    public Map<String, String> index() {
        return Map.of("resource", "{{.Kebab}}");
    }
}
`

const springTest = `package {{.JavaPackage}}.controller;

import org.junit.jupiter.api.Test;
import org.springframework.boot.test.context.SpringBootTest;

@SpringBootTest
class {{.Pascal}}ControllerTest {
    @Test
    void contextLoads() {
    }
}
`

const springFilter = `package {{.JavaPackage}}.filter;

import jakarta.servlet.FilterChain;
import jakarta.servlet.ServletException;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.springframework.stereotype.Component;
import org.springframework.web.filter.OncePerRequestFilter;

import java.io.IOException;

@Component
public class {{.Pascal}}Filter extends OncePerRequestFilter {
    @Override
    protected void doFilterInternal(HttpServletRequest request, HttpServletResponse response, FilterChain filterChain)
            throws ServletException, IOException {
        filterChain.doFilter(request, response);
    }
}
`

const springAnnotation = `package {{.JavaPackage}}.annotation;

import java.lang.annotation.ElementType;
import java.lang.annotation.Retention;
import java.lang.annotation.RetentionPolicy;
import java.lang.annotation.Target;

@Target(ElementType.METHOD)
@Retention(RetentionPolicy.RUNTIME)
public @interface {{.Pascal}} {
}
`

const springNotFoundException = `package {{.JavaPackage}}.exception;

public class ResourceNotFoundException extends RuntimeException {
    public ResourceNotFoundException(String message) {
        super(message);
    }
}
`

const springExceptionHandler = `package {{.JavaPackage}}.exception;

import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.MethodArgumentNotValidException;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.RestControllerAdvice;

import java.time.Instant;
import java.util.HashMap;
import java.util.Map;

@RestControllerAdvice
public class GlobalExceptionHandler {

    @ExceptionHandler(ResourceNotFoundException.class)
    public ResponseEntity<Map<String, Object>> handleNotFound(ResourceNotFoundException ex) {
        return ResponseEntity.status(HttpStatus.NOT_FOUND).body(Map.of(
                "status", 404,
                "message", ex.getMessage(),
                "timestamp", Instant.now().toString()
        ));
    }

    @ExceptionHandler(MethodArgumentNotValidException.class)
    public ResponseEntity<Map<String, String>> handleValidation(MethodArgumentNotValidException ex) {
        Map<String, String> errors = new HashMap<>();
        ex.getBindingResult().getFieldErrors().forEach(err -> errors.put(err.getField(), err.getDefaultMessage()));
        return ResponseEntity.badRequest().body(errors);
    }
}
`

const springInterceptor = `package {{.JavaPackage}}.interceptor;

import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.springframework.stereotype.Component;
import org.springframework.web.servlet.HandlerInterceptor;

@Component
public class {{.Pascal}}Interceptor implements HandlerInterceptor {
    @Override
    public boolean preHandle(HttpServletRequest request, HttpServletResponse response, Object handler) {
        return true;
    }
}
`

const springMapStructMapper = `package {{.JavaPackage}}.mapper;

import org.mapstruct.Mapper;
import org.mapstruct.MappingConstants;
import org.mapstruct.ReportingPolicy;

@Mapper(componentModel = MappingConstants.ComponentModel.SPRING, unmappedTargetPolicy = ReportingPolicy.IGNORE)
public interface {{.Pascal}}Mapper {
    // Define mapping methods, e.g.:
    // {{.Pascal}}Dto toDto({{.Pascal}}Entity entity);
}
`

const springManualMapper = `package {{.JavaPackage}}.mapper;

import org.springframework.stereotype.Component;

@Component
public class {{.Pascal}}Mapper {
    public <T> T toDto(T source) {
        return source;
    }
}
`

const springValidator = `package {{.JavaPackage}}.validation;

import org.springframework.stereotype.Component;

@Component
public class {{.Pascal}}Validator {
    public boolean isValid(String value) {
        return value != null && !value.isBlank();
    }
}
`

const springPagination = `package {{.JavaPackage}}.dto;

import java.util.List;

public record PageResponse<T>(List<T> items, long total, int page, int limit) {}
`

const springEntity = `package {{.JavaPackage}}.entity;

import jakarta.persistence.*;
import org.springframework.data.annotation.CreatedDate;
import org.springframework.data.annotation.LastModifiedDate;
import org.springframework.data.jpa.domain.support.AuditingEntityListener;

import java.time.Instant;

@Entity
@Table(name = "{{.Kebab}}")
@EntityListeners(AuditingEntityListener.class)
public class {{.Pascal}}Entity {
    @Id
    @GeneratedValue(strategy = GenerationType.UUID)
    private String id;

    @CreatedDate
    @Column(nullable = false, updatable = false)
    private Instant createdAt;

    @LastModifiedDate
    @Column(nullable = false)
    private Instant updatedAt;

    public String getId() { return id; }
    public Instant getCreatedAt() { return createdAt; }
    public Instant getUpdatedAt() { return updatedAt; }
}
`

const springGraphqlController = `package {{.JavaPackage}}.controller;

import org.springframework.graphql.data.method.annotation.Argument;
import org.springframework.graphql.data.method.annotation.QueryMapping;
import org.springframework.stereotype.Controller;

import java.util.Map;

@Controller
public class {{.Pascal}}GraphqlController {
    @QueryMapping
    public Map<String, String> {{.Camel}}(@Argument String id) {
        return Map.of("id", id, "name", "{{.Kebab}}");
    }
}
`

const springKafkaConsumer = `package {{.JavaPackage}}.messaging;

import org.springframework.kafka.annotation.KafkaListener;
import org.springframework.stereotype.Component;

@Component
public class {{.Pascal}}Consumer {
    @KafkaListener(topics = "{{.Kebab}}.events", groupId = "${KAFKA_GROUP_ID:{{.Project.ProjectName | lower}}-group}")
    public void onMessage(String payload) {
        // Process {{.Kebab}} event
    }
}
`

const springRabbitConsumer = `package {{.JavaPackage}}.messaging;

import org.springframework.amqp.rabbit.annotation.RabbitListener;
import org.springframework.stereotype.Component;

@Component
public class {{.Pascal}}Consumer {
    @RabbitListener(queues = "{{.Kebab}}.events")
    public void onMessage(String payload) {
        // Process {{.Kebab}} event
    }
}
`

const springValidationRecord = `package {{.JavaPackage}}.dto;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Size;

public record Create{{.Pascal}}Request(
        @NotBlank @Size(min = 1, max = 120) String name
) {}
`
