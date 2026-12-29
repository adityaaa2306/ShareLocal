const $ = s => document.querySelector(s);
const fields = {new:'New browsers',view:'Page views','copy-install':'Install copies',brew:'Brew post-installs',first:'New CLI profiles',firstLink:'First links',launch:'CLI starts',ready:'Links issued',review:'Review links','copy-run':'Run copies','copy-review':'Review copies',demo:'Demo interactions',github:'GitHub clicks',downloads:'Release clicks'};
const columns = {daily:'Daily browsers',active:'Active CLI profiles',...fields};
let days, rows;
function card(parent,label,value){
  const box=document.createElement('article');
  box.textContent=label;
  const num=document.createElement('strong');
  num.textContent=value.toLocaleString();
  box.append(num);
  $(parent).append(box);
}
function draw(){
  const span=Number($('select').value);
  const day=i=>new Date(Date.now()-86400000*i).toISOString().slice(0,10);
  const dates=span?Array.from({length:span},(_,i)=>day(i)):Object.keys(days).sort().reverse();
  $('#cards').replaceChildren();
  for(const [key,label] of Object.entries(fields))
    card('#cards',label,dates.reduce((sum,d)=>sum+(days[d]?.[key]||0),0));
  rows=[['Date',...Object.values(columns)],...dates.map(d=>[d,...Object.keys(columns).map(k=>days[d]?.[k]||0)])];
  $('table').replaceChildren();
  for(const row of rows){
    const tr=$('table').insertRow();
    for(const cell of row) tr.insertCell().textContent=cell;
  }
}
$('select').onchange=draw;
$('#csv').onclick=()=>{
  const link=document.createElement('a');
  link.href=URL.createObjectURL(new Blob([rows.map(r=>r.join(',')).join('\n')],{type:'text/csv'}));
  link.download='sharelocal-daily.csv';link.click();
  setTimeout(()=>URL.revokeObjectURL(link.href),1000);
};
$('form').onsubmit=async e=>{
  e.preventDefault();
  const msg=$('[role=status]');
  msg.textContent='Loading…';
  try {
    const r=await fetch('/api/metrics',{headers:{Authorization:'Bearer '+$('input').value.trim()}});
    if(!r.ok)throw Error(r.status===401?'Check the dashboard key.':'Metrics unavailable.');
    days=await r.json();
    draw(); $('section').hidden=false;
    msg.textContent='Updated '+new Date().toLocaleString();
    $('form button').textContent='Refresh';
  } catch(err){msg.textContent=err.message;return;}
  $('#assets').replaceChildren();
  try{
    let archives=0,vsix=0;
    for(let page=1;;page++){
      const res=await fetch('https://api.github.com/repos/adityaaa2306/ShareLocal/releases?per_page=100&page='+page,{credentials:'omit'});
      if(!res.ok)throw Error();
      const releases=await res.json();
      for(const release of releases)for(const a of release.assets){
        if(a.name.endsWith('.tar.gz')) archives+=a.download_count;
        if(a.name.endsWith('.vsix')) vsix+=a.download_count;
      }
      if(releases.length<100)break;
    }
    card('#assets','CLI archives',archives);card('#assets','VS Code packages',vsix);
  }catch{$('#assets').textContent='GitHub downloads unavailable.';}
};
