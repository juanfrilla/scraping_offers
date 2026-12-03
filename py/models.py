from datetime import datetime

from pydantic import BaseModel, ConfigDict, HttpUrl


class Job(BaseModel):
    model_config = ConfigDict(extra="forbid")

    id: int
    title: str
    company: str
    location: str
    url: HttpUrl
    date_posted: datetime
    modality: str
    platform: str
    keyword_appeared: str
    logo_url: str | None = None
    external_id: str
    created_at: datetime
    updated_at: datetime
