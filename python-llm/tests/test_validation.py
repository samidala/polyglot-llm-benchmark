import pytest
from app.models.schema import LLMStructuredOutput, CategoryEnum
from app.retry.logic import parse_and_validate, get_correction_prompt
from pydantic import ValidationError
import json

def test_validation_success():
    raw = '{"id": "123", "category": "A", "score": 0.8, "reasoning": "test"}'
    result = parse_and_validate(raw, LLMStructuredOutput)
    assert result.id == "123"
    assert result.category == CategoryEnum.A
    assert result.score == 0.8

def test_validation_with_markdown():
    raw = 'Some preamble\n```json\n{"id": "123", "category": "B", "score": 0.5, "reasoning": "markdown test"}\n```\nPostamble'
    result = parse_and_validate(raw, LLMStructuredOutput)
    assert result.id == "123"
    assert result.category == CategoryEnum.B

def test_validation_failure_extra_field():
    raw = '{"id": "123", "category": "A", "score": 0.8, "reasoning": "test", "extra": "fail"}'
    with pytest.raises(ValidationError):
        parse_and_validate(raw, LLMStructuredOutput)

def test_validation_failure_invalid_category():
    raw = '{"id": "123", "category": "Z", "score": 0.8, "reasoning": "test"}'
    with pytest.raises(ValidationError):
        parse_and_validate(raw, LLMStructuredOutput)

def test_correction_prompt():
    prompt = get_correction_prompt(LLMStructuredOutput)
    assert "LLMStructuredOutput" in prompt or "category" in prompt
    assert "ONLY valid JSON" in prompt
