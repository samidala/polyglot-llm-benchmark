from pydantic import BaseModel, Field, field_validator
from enum import Enum
from typing import Optional

class CategoryEnum(str, Enum):
    A = "A"
    B = "B"
    C = "C"

class LLMStructuredOutput(BaseModel):
    id: str = Field(..., description="A unique identifier for the output")
    category: CategoryEnum = Field(..., description="The category of the output")
    score: float = Field(..., ge=0, le=1, description="A score between 0 and 1")
    reasoning: str = Field(..., description="Explanation for the score and category")

    class Config:
        extra = "forbid"
