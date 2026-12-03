GRANT SELECT ON TABLE public.jobs TO anon;
GRANT SELECT ON TABLE public.jobs TO authenticated;

CREATE POLICY "Allow public read access"
ON public.jobs
FOR SELECT
TO anon, authenticated
USING (true);