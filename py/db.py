import psycopg
import streamlit as st
from psycopg.rows import dict_row


def get_connection():
    return psycopg.connect(
        st.secrets["database"]["url"],
        row_factory=dict_row,
    )


def get_jobs():
    with get_connection() as conn:
        with conn.cursor() as cur:
            cur.execute("SELECT * FROM jobs ORDER BY updated_at DESC")
            return cur.fetchall()
