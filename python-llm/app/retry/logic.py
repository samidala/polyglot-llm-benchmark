import json
import logging
from typing import Any, Dict, Optional, Type, TypeVar
from pydantic import BaseModel, ValidationError

T = TypeVar("T", bound=BaseModel)

logger = logging.getLogger(__name__)

def parse_and_validate(raw_output: str, schema_class: Type[T]) -> T:
    """Parses raw text as JSON and validates against the Pydantic schema."""
    # Try to find JSON block if it's wrapped in triple backticks
    content = raw_output.strip()
    if "```json" in content:
        content = content.split("```json")[-1].split("```")[0].strip()
    elif "```" in content:
        content = content.split("```")[-1].split("```")[0].strip()
    
    try:
        data = json.loads(content)
        return schema_class(**data)
    except (json.JSONDecodeError, ValidationError) as e:
        logger.warning(f"Validation failed: {str(e)}")
        raise e

def get_correction_prompt(schema_class: Type[T]) -> str:
    """Generates a correction prompt with the required JSON schema."""
    schema_json = json.dumps(schema_class.model_json_schema(), indent=2)
    return (
        f"Your previous output did not match the required JSON schema. "
        f"Return ONLY valid JSON matching this schema: {schema_json}. "
        f"Do not include any preamble or extra text."
    )
