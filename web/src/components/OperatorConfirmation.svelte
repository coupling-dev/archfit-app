<script lang="ts">
 import { postJSON, explain, type ApiError, type Session } from '../lib/api';
 let { session }: {session:Session} = $props();
 let installation=$state('');
 let attempt=$state('');
 let metadata=$state<{UserID:number;RepositoryID:number;AttemptID:string}|null>(null);
 let token=$state('');
 let verified=$state(false);
 let error=$state('');
 let busy=$state(false);
 let generation=0;
 let selected: {installation:number;attempt:string}|null=null;
 async function act(action:'lookup'|'issue'|'revoke') {
  const version=generation;
  const body=action==='lookup'?{installation:Number(installation),attempt}:selected;
  if(!body)return;
  busy=true;token='';error='';
  try {
   // Actions stay bound to the identity the operator actually looked up.
   if(action==='lookup'){metadata=null;verified=false;const found=await postJSON<{UserID:number;RepositoryID:number;AttemptID:string}>('/api/admin/confirmations/lookup',session.csrf,body);if(version===generation){metadata=found;selected=body;}}
   else if(action==='issue'){const v=await postJSON<{token:string}>('/api/admin/confirmations/issue',session.csrf,body);if(version===generation)token=v.token;}
   else {await postJSON('/api/admin/confirmations/revoke',session.csrf,body);verified=false;}
  } catch(e){error=explain(e as ApiError,window.location.pathname);}
  finally{busy=false;}
 }
 function changed(){generation++;selected=null;metadata=null;token='';verified=false;}
</script>
<section class="box">
 <div class="box-body stack">
 <h2>First-passkey confirmations</h2>
 <p>Verify the owner through a contact you knew before this request, such as the email thread of the beta admission. Send the token only to that contact. Never send a token through a GitHub issue, pull request, shared document, or a contact supplied by the request.</p>
 <label>Installation ID <input type="text" inputmode="numeric" bind:value={installation} oninput={changed} /></label>
 <label>Attempt ID <input type="text" bind:value={attempt} oninput={changed} /></label>
 <button class="btn" disabled={busy || !installation || !attempt} onclick={() => act('lookup')}>Find confirmation</button>
 {#if metadata}
 <p>GitHub user ID {metadata.UserID}, repository ID {metadata.RepositoryID}.</p>
 <label><input type="checkbox" bind:checked={verified} /> I verified this owner through a contact I knew before this request.</label>
 <button class="btn primary" disabled={busy || !verified} onclick={() => act('issue')}>Issue token</button>
 <button class="btn danger" disabled={busy} onclick={() => act('revoke')}>Revoke token</button>
 {/if}
 {#if token}<div role="status"><p>Shown once. Send it only to the verified contact. Single use; expires in 10 minutes. Do not log or screenshot it.</p><code>{token}</code><button class="btn" onclick={() => token=''}>Hide token</button></div>{/if}
 {#if error}<p class="flash error" role="alert">{error}</p>{/if}
 </div>
</section>
