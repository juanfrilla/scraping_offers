import streamlit as st
from supabase import create_client


@st.cache_resource
def get_supabase():
    return create_client(
        st.secrets["supabase"]["url"],
        st.secrets["supabase"]["key"],
    )


def get_jobs(page=0, page_size=100):
    response = (
        get_supabase()
        .table("jobs")
        .select("*")
        .order("updated_at", desc=True)
        .range(page * page_size, (page + 1) * page_size - 1)
        .execute()
    )

    return response.data
