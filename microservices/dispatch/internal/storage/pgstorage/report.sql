WITH period AS (
 SELECT id, $2::date::timestamp AT TIME ZONE timezone AS lo,
 ($3::date+1)::timestamp AT TIME ZONE timezone AS hi FROM branches WHERE id=$1
), visits AS (
 SELECT o.id,o.status,o.corrected,o.time_window_start AS start_at,o.time_window_end AS end_at,
 s.courier_id,i.travel_seconds,o.duration_minutes,
 h.arrival,h.finish,h.started
 FROM period b JOIN orders o ON o.time_window_start>=b.lo AND o.time_window_start<b.hi
 LEFT JOIN plan_items i ON i.order_id=o.id
 LEFT JOIN courier_plans p ON p.id=i.plan_id
 JOIN courier_shifts s ON s.id=coalesce(p.shift_id,o.original_shift_id) AND s.branch_id=b.id
 CROSS JOIN LATERAL (
 SELECT min(changed_at) FILTER(WHERE new_status='arrived') arrival,
 min(changed_at) FILTER(WHERE new_status='in_progress') started,
 min(changed_at) FILTER(WHERE new_status='completed') finish
 FROM order_status_history WHERE order_id=o.id
 ) h
), active AS (SELECT * FROM visits WHERE status<>'cancelled'),
capacity AS (
 SELECT courier_id,sum(extract(epoch FROM least(end_at,hi)-greatest(start_at+preparation_minutes*interval '1 minute',lo))) available
 FROM courier_shifts s JOIN period b ON b.id=s.branch_id
 WHERE s.status<>'cancelled' AND least(end_at,hi)>greatest(start_at+preparation_minutes*interval '1 minute',lo)
 GROUP BY courier_id
), workload AS (
 SELECT courier_id,count(*) jobs,sum(duration_minutes*60+coalesce(travel_seconds,0)) planned,
 sum(extract(epoch FROM finish-started)) actual,count(finish-started) measured
 FROM active GROUP BY courier_id
), team AS (
 SELECT c.id,c.full_name AS name,coalesce(jobs,0) jobs,coalesce(available,0) available,
 coalesce(planned,0) planned,actual,coalesce(measured,0) measured,
 round(100*coalesce(planned,0)/nullif(available,0),1) utilization
 FROM capacity FULL JOIN workload USING(courier_id) JOIN couriers c ON c.id=courier_id
)
SELECT json_build_object(
 'total',(SELECT count(*) FROM visits),'cancelled',(SELECT count(*) FROM visits WHERE status='cancelled'),
 'corrected',(SELECT count(*) FROM visits WHERE corrected),
 'completed',count(*) FILTER(WHERE status='completed'),
 'early',count(*) FILTER(WHERE arrival<start_at),'late',count(*) FILTER(WHERE arrival>end_at),
 'onTime',count(*) FILTER(WHERE arrival BETWEEN start_at AND end_at),
 'missing',count(*) FILTER(WHERE arrival IS NULL AND end_at<now()),
 'pending',count(*) FILTER(WHERE arrival IS NULL AND end_at>=now()),
 'sla',round(100.0*count(*) FILTER(WHERE arrival BETWEEN start_at AND end_at)/nullif(count(arrival),0),2),
 'deviation',round(avg(abs(extract(epoch FROM arrival-start_at)))/60,2),
 'engineers',coalesce((SELECT json_agg(team ORDER BY name,id) FROM team),'[]')
) FROM active
