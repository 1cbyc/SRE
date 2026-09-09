from functools import lru_cache
from typing import Literal

from pydantic import AnyHttpUrl, Field, SecretStr, field_validator
from pydantic_settings import BaseSettings, SettingsConfigDict


class Settings(BaseSettings):
    model_config = SettingsConfigDict(env_prefix="PYKIT_", extra="ignore")

    service_name: str = Field(
        default="pykit", min_length=1, max_length=63, pattern=r"^[a-z][a-z0-9-]*$"
    )
    environment: Literal["development", "test", "staging", "production"] = "development"
    log_level: Literal["DEBUG", "INFO", "WARNING", "ERROR", "CRITICAL"] = "INFO"
    host: str = "127.0.0.1"
    port: int = Field(default=8000, ge=1, le=65535)
    database_url: SecretStr
    database_pool_min_size: int = Field(default=1, ge=1, le=20)
    database_pool_max_size: int = Field(default=10, ge=1, le=100)
    database_command_timeout_seconds: float = Field(default=5.0, gt=0, le=30)
    readiness_timeout_seconds: float = Field(default=1.0, gt=0, le=10)
    otel_enabled: bool = False
    otel_endpoint: AnyHttpUrl | None = None

    @field_validator("database_url")
    @classmethod
    def validate_database_url(cls, value: SecretStr) -> SecretStr:
        if not value.get_secret_value().startswith(("postgresql://", "postgres://")):
            raise ValueError("database_url must use postgresql:// or postgres://")
        return value

    def model_post_init(self, __context: object) -> None:
        if self.database_pool_min_size > self.database_pool_max_size:
            raise ValueError("database_pool_min_size cannot exceed database_pool_max_size")
        if self.otel_enabled and self.otel_endpoint is None:
            raise ValueError("otel_endpoint is required when otel_enabled is true")


@lru_cache(maxsize=1)
def get_settings() -> Settings:
    return Settings.model_validate({})
