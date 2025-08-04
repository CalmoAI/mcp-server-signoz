# SigNoz MCP Schema Validation

This document describes the comprehensive schema validation system for SigNoz MCP tools, designed to ensure compatibility with all AI providers, especially Google Gemini.

## Quick Start

**Run all validations:**
```bash
./scripts/validate.sh
```

**Fast Gemini-only validation:**
```bash
go run scripts/comprehensive_schema_validator.go --gemini-only
```

## Validation Tools

### 1. Unified Schema Validator (`scripts/comprehensive_schema_validator.go`)

The main validation tool with multiple modes:

#### **Comprehensive Mode (Default)**
```bash
go run scripts/comprehensive_schema_validator.go
```
- Validates all 9 SigNoz MCP tools
- Checks JSON Schema compliance
- Validates SigNoz naming conventions
- Comprehensive reporting with statistics

#### **Gemini-Only Mode (Fast)**
```bash
go run scripts/comprehensive_schema_validator.go --gemini-only
```
- Focus on the critical Gemini API compatibility issue
- Tests the specific array schema fix
- JSON serialization validation
- ~10x faster for CI/CD pipelines

#### **Export Mode**
```bash
go run scripts/comprehensive_schema_validator.go --export
# or
go run scripts/comprehensive_schema_validator.go --gemini-only --export
```
- Exports complete schemas to JSON files
- Generates validation reports
- Useful for external validation tools

### 2. Unit Tests (`pkg/mcp/server/schema_validation_test.go`)

```bash
go test ./pkg/mcp/server -run TestArraySchemaValidation -v
go test ./pkg/mcp/server -run TestSpecificGeminiValidationIssue -v
```

### 3. Integrated Script (`scripts/validate.sh`)

```bash
./scripts/validate.sh              # Full validation
./scripts/validate.sh --export     # With schema export
./scripts/validate.sh --ci         # CI/CD mode with special output
```

## What Gets Validated

### ✅ Critical Gemini Issue
- **Array Properties**: All arrays must have proper `items` definitions
- **JSON Serialization**: Tests what actually gets sent to APIs
- **Schema Structure**: Validates against JSON Schema standards

### ✅ Comprehensive Validation
- **Basic Structure**: Tool names, descriptions, schema types
- **Input Schemas**: Object types, property definitions
- **Required Fields**: All required fields exist in properties
- **Data Types**: String/date-time for timestamps, proper enums
- **SigNoz Conventions**: Naming patterns, parameter consistency
- **Constraints**: Number ranges, string formats

## Validation Results

### Perfect Scores ✅
```
📈 Statistics:
   • Total tools validated: 9
   • Tools with array properties: 1
   • Array properties checked: 2
   • Array properties valid: 2/2 ✅
   • Total required fields: 20
   • Total optional fields: 7

📋 Schema Compliance Summary:
   • JSON Schema compliant: ✅ PASS
   • Gemini API compatible: ✅ PASS
   • SigNoz conventions: ✅ PASS
```

## Integration

### GitHub Actions
```yaml
- name: Validate MCP Schemas
  run: ./scripts/validate.sh --ci
```

### Pre-commit Hook
```bash
#!/bin/bash
cd mcp-servers/mcp-server-signoz
./scripts/validate.sh
```

### Development Workflow
```bash
# After making schema changes
go run scripts/comprehensive_schema_validator.go --gemini-only  # Quick check
./scripts/validate.sh  # Full validation before commit
```

## Understanding the Gemini Issue

The critical issue we fixed was that Google Gemini requires **all array properties to have `items` definitions** in JSON Schema. Our fix:

**Before (Rejected by Gemini):**
```json
"filters": {
  "type": "array",
  "description": "Optional filters for the query"
}
```

**After (Accepted by Gemini):**
```json
"filters": {
  "type": "array", 
  "description": "Optional filters for the query",
  "items": {
    "type": "object"
  }
}
```

## Troubleshooting

### Validation Fails
1. Check the error messages in the output
2. Run `--gemini-only` mode for faster debugging
3. Export schemas to examine JSON structure

### CI/CD Integration
- Use `./scripts/validate.sh --ci` for special CI output
- Exit codes: 0 = success, 1 = validation failed
- All tools are tested against the actual schema definitions

### Performance
- **Comprehensive validation**: ~1-2 seconds
- **Gemini-only validation**: ~200ms  
- **Unit tests**: ~500ms

The validation system ensures your SigNoz MCP tools work with all AI providers! 🎉