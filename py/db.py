import streamlit as st
from supabase import create_client

from models import Job


@st.cache_resource
def get_supabase():
    return create_client(
        st.secrets["supabase"]["url"],
        st.secrets["supabase"]["key"],
    )


def get_jobs(page=0, page_size=100) -> list[Job]:
    response = (
        get_supabase()
        .table("jobs")
        .select("*")
        .order("updated_at", desc=True)
        .range(page * page_size, (page + 1) * page_size - 1)
        .execute()
    )

    return [Job.model_validate(job) for job in response.data]
