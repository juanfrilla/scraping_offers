import os
import threading
import time
from datetime import UTC, date, datetime, timedelta

import streamlit as st
from dotenv import load_dotenv

from db import get_jobs

load_dotenv()


@st.cache_resource
def get_scraper_lock():
    return threading.Lock()


@st.cache_data(ttl=86400, show_spinner=False)
def get_jobs_data() -> list:
    """Obtiene los jobs directamente de Supabase."""

    env = os.getenv("ENV", "production")

    if env == "test":
        return []

    start = time.perf_counter()

    st.write("2. Inicializando conexión con Supabase...")

    try:
        jobs = get_jobs()

        elapsed = time.perf_counter() - start

        st.write(f"3. Consulta completada en {elapsed:.2f} segundos")
        st.write(f"4. Jobs recibidos: {len(jobs)}")

        return jobs

    except Exception as e:
        st.error(f"Error consultando Supabase: {type(e).__name__}: {e}")
        raise


st.write("1. Streamlit ha arrancado")

with st.spinner("Loading jobs..."):
    start = time.perf_counter()
    jobs = get_jobs_data()
    st.write(f"5. Tiempo total de carga: {time.perf_counter() - start:.2f} segundos")


st.sidebar.header("Filters")

platforms = sorted({job.platform for job in jobs})
selected_platform = st.sidebar.selectbox("Platform", ["All"] + platforms)

jobs_after_platform = [
    j for j in jobs if selected_platform == "All" or j.platform == selected_platform
]

companies = sorted({j.company for j in jobs_after_platform})
selected_company = st.sidebar.selectbox("Company", ["All"] + companies)

jobs_after_company = [
    j
    for j in jobs_after_platform
    if selected_company == "All" or j.company == selected_company
]

locations = sorted({j.location or "N/A" for j in jobs_after_company})
selected_location = st.sidebar.selectbox("Location", ["All"] + locations)

jobs_after_location = [
    j
    for j in jobs_after_company
    if selected_location == "All" or j.location == selected_location
]

modalities = sorted({j.modality for j in jobs_after_location})
selected_modality = st.sidebar.selectbox("Modality", ["All"] + modalities)

job_dates = [job.date_posted.date() for job in jobs if job.date_posted]

min_date = min(job_dates) if job_dates else date.today()
max_date = max(job_dates) if job_dates else date.today()

date_range = st.sidebar.date_input(
    "Filter by date posted (range)",
    min_value=min_date,
    max_value=max_date,
    value=(min_date, max_date),
    format="DD/MM/YYYY",
)

if isinstance(date_range, tuple) and len(date_range) == 2:
    start_date, end_date = date_range
else:
    start_date = end_date = None

filtered_jobs = [
    job
    for job in jobs_after_location
    if (selected_modality == "All" or job.modality == selected_modality)
    and (
        (not start_date or not end_date)
        or (start_date <= job.date_posted.date() <= end_date)
    )
]

sorted_jobs_by_datetime = sorted(
    filtered_jobs,
    key=lambda x: x.date_posted,
    reverse=True,
)

st.title(
    f"Web Scraping Offers in or from Spain ({len(sorted_jobs_by_datetime)} results)"
)

for job in sorted_jobs_by_datetime:
    raw_date = job.date_posted

    is_new = False
    date_posted = "N/A"

    if raw_date:
        now = datetime.now(UTC)

        if raw_date.tzinfo is None:
            raw_date = raw_date.replace(tzinfo=UTC)

        is_new = timedelta(0) <= (now - raw_date) < timedelta(days=3)
        date_posted = raw_date.strftime("%d/%m/%Y")

    with st.container():
        title = job.title or "No title"
        st.subheader(f"{title} 🆕" if is_new else title)

        col_logo, col_info, col_button = st.columns([1, 4, 1.5])

        with col_logo:
            logo_url = job.logo_url or None

            if logo_url:
                st.image(str(logo_url), width=80)
            else:
                st.write("🏢")

        with col_info:
            st.write(f"**{job.company or 'N/A'}**")
            st.write(f"📍 {job.location or 'N/A'} | 💼 {job.modality or 'N/A'}")
            st.write(f"📅 Posted: {date_posted} | 🌐 {job.platform or 'N/A'}")
            st.write("**Keyword appeared:** " + (job.keyword_appeared or "N/A"))

        with col_button:
            st.markdown(
                f"""<a href="{job.url or "#"}" target="_blank">
                    <button style="width:100%; border-radius:5px;
                    background-color:#007BFF; color:white; border:none;
                    padding:10px;">
                        Apply Here
                    </button>
                </a>""",
                unsafe_allow_html=True,
            )

    st.write("---")
