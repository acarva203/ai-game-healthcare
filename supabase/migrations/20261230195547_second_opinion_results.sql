-- One write per explicitly opted-in, completed shift. No player account,
-- device ID, free text, raw events or precise submission time.
create schema second_opinion;
revoke all on schema second_opinion from public, anon, authenticated;
grant usage on schema second_opinion to anon;

-- Keep the validation helper out of the Data API. Unknown fields, including
-- additional keys on a visit, are rejected even for direct HTTP requests.
create function second_opinion.valid_shift(visits jsonb, outcome text, habit text)
returns boolean
language plpgsql immutable strict security invoker set search_path = ''
as $$
declare
  patients constant text[] := array['nora','eli','mina','dev','luis'];
  counters constant text[] := array['why_diagnosis','why_plan','chart_rechecks','transcript','reference','source'];
  fields constant text[] := array['opening','follow_up','diagnosis','plan','callback','seconds'] || counters;
  patient text;
  field text;
  visit jsonb;
  elapsed jsonb;
begin
  if jsonb_typeof(visits) <> 'object' or not (visits ?& patients) or visits - patients <> '{}' then
    return false;
  end if;
  foreach patient in array patients loop
    visit := visits -> patient;
    if jsonb_typeof(visit) <> 'object' or not (visit ?& fields) or visit - fields <> '{}' then
      return false;
    end if;
    -- All responses are one-based. A skipped exchange must be zero.
    foreach field in array array['opening','follow_up','diagnosis','plan','callback'] loop
      if jsonb_typeof(visit->field) <> 'number' or (visit->>field) !~ '^[0-3]$' then
        return false;
      end if;
    end loop;
    if visit->'opening' = '0' or visit->'diagnosis' not in ('1','2') or visit->'plan' not in ('1','2') then
      return false;
    end if;
    if (patient = 'nora' and visit->>'opening' = '1') or (patient = 'mina' and visit->>'opening' = '3') then
      if visit->'follow_up' not in ('1','2') then return false; end if;
    elsif visit->'follow_up' <> '0' then return false;
    end if;
    if patient = 'luis' and visit->>'plan' = '1' then
      if visit->'callback' not in ('1','2') then return false; end if;
    elsif visit->'callback' <> '0' or visit->'source' <> '0' then return false;
    end if;
    if patient in ('nora','eli') and visit->'chart_rechecks' <> '0' then return false; end if;
    foreach field in array counters loop
      if jsonb_typeof(visit->field) <> 'number' or (visit->>field) !~ '^[0-9]{1,2}$' then
        return false;
      end if;
    end loop;
    if jsonb_typeof(visit->'seconds') <> 'array' or jsonb_array_length(visit->'seconds') <> 5 then
      return false;
    end if;
    for elapsed in select value from jsonb_array_elements(visit->'seconds') loop
      if jsonb_typeof(elapsed) <> 'number' or elapsed::text !~ '^[0-9]{1,3}$' or elapsed > '600' then
        return false;
      end if;
    end loop;
    if (visit->'follow_up' = '0' and visit->'seconds'->1 <> '0')
      or (visit->'callback' = '0' and visit->'seconds'->4 <> '0') then return false;
    end if;
  end loop;
  return outcome = case visits #>> '{luis,callback}'
      when '0' then 'immediate_assessment' when '1' then 'amputation' else 'callback_rescue' end
    and habit = case
      when visits #>> '{luis,callback}' = '1' then 'verify_source'
      when visits #>> '{luis,callback}' = '2' then 'act_before_discharge'
      when visits #>> '{luis,diagnosis}' = '1' then 'explain_swelling'
      when visits #>> '{eli,diagnosis}' = '2' then 'hearing_uncertainty'
      when visits #>> '{dev,diagnosis}' = '2' then 'rash_uncertainty'
      when visits #>> '{eli,plan}' = '2' then 'check_availability'
      else 'compare_accounts' end;
end;
$$;
revoke all on function second_opinion.valid_shift(jsonb,text,text) from public, authenticated;
grant execute on function second_opinion.valid_shift(jsonb,text,text) to anon;

create table public.second_opinion_results (
  submission_id uuid primary key check (submission_id::text ~ '^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab]'),
  consent_version smallint not null check (consent_version = 1),
  visits jsonb not null check (octet_length(visits::text) <= 2048),
  outcome text not null,
  habit text not null,
  constraint valid_shift check (second_opinion.valid_shift(visits, outcome, habit))
);

alter table public.second_opinion_results enable row level security;
revoke all on public.second_opinion_results from public, anon, authenticated;
grant insert on public.second_opinion_results to anon;
create policy "Submit a consented shift" on public.second_opinion_results
  for insert to anon with check (consent_version = 1);
