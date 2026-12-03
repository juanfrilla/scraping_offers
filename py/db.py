import streamlit as st
from supabase import create_client

from models import Job


@st.cache_resource
def get_supabase():
    return create_client(
        st.secrets["supabase"]["url"],
        st.secrets["supabase"]["key"],
    )


def get_jobs() -> list[Job]:
    response = (
        get_supabase()
        .table("jobs")
        .select("*")
        .order("updated_at", desc=True)
        .execute()
    )

    return [Job.model_validate(job) for job in response.data]
