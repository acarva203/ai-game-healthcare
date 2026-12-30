-- Run in the SQL editor as the database owner. No test data is retained.
begin;
set local role anon;
do $$
declare
  id uuid := gen_random_uuid();
  visits jsonb;
  bad jsonb;
begin
  if has_table_privilege('anon','public.second_opinion_results','select,update,delete,truncate') or
     has_table_privilege('authenticated','public.second_opinion_results','select,insert,update,delete,truncate') then
    raise exception 'Unexpected access to player results';
  end if;
  select jsonb_object_agg(patient, '{
    "opening":2,"follow_up":0,"diagnosis":1,"plan":2,"callback":0,
    "seconds":[3,0,5,8,0],"why_diagnosis":0,"why_plan":1,"chart_rechecks":0,
    "transcript":1,"reference":0,"source":0
  }'::jsonb) into visits from unnest(array['nora','eli','mina','dev','luis']) patient;

  insert into public.second_opinion_results values (id,1,visits,'immediate_assessment','explain_swelling');
  begin
    insert into public.second_opinion_results values (id,1,visits,'immediate_assessment','explain_swelling');
    raise exception 'Duplicate submission succeeded';
  exception when unique_violation then null;
  end;
  begin
    insert into public.second_opinion_results values (gen_random_uuid(),0,visits,'immediate_assessment','explain_swelling');
    raise exception 'Missing consent succeeded';
  exception when insufficient_privilege or check_violation then null;
  end;
  foreach bad in array array[
    visits - 'dev',
    jsonb_set(visits,'{eli,email}','"example"'),
    jsonb_set(visits,'{nora,seconds,2}','601'),
    jsonb_set(visits,'{mina,follow_up}','2'),
    jsonb_set(visits,'{dev,diagnosis}','null'),
    jsonb_set(visits,'{luis,callback}','1')
  ] loop
    begin
      insert into public.second_opinion_results values (gen_random_uuid(),1,bad,'immediate_assessment','explain_swelling');
      raise exception 'Invalid shift accepted';
    exception when check_violation then null;
    end;
  end loop;
  visits := jsonb_set(jsonb_set(visits,'{luis,plan}','1'),'{luis,callback}','1');
  insert into public.second_opinion_results values (gen_random_uuid(),1,visits,'amputation','verify_source');
  visits := jsonb_set(visits,'{luis,callback}','2');
  insert into public.second_opinion_results values (gen_random_uuid(),1,visits,'callback_rescue','act_before_discharge');
end;
$$;
rollback;
