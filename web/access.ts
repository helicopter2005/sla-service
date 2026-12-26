import Keycloak from "keycloak-js"
export let sso:Keycloak|undefined
export const signOut=()=>sso?sso.logout({redirectUri:location.origin+"/"}):location.reload()
export async function connect(){
 const res=await fetch("/v1/access",{method:"POST"})
 if(!res.ok)throw Error()
 const {issuer}=await res.json()
 if(!issuer)return
 sso=new Keycloak({url:issuer.split("/realms/")[0],realm:"sla",clientId:"sla-web"})
 const ok=await sso.init({onLoad:"login-required",pkceMethod:"S256",checkLoginIframe:false,redirectUri:location.origin+location.pathname})
 if(!ok)throw Error()
}
export async function authorization(key:string){
 if(!sso)return "Basic "+key
 try{await sso.updateToken(30)}catch{await sso.login();throw Error()}
 return "Bearer "+sso.token
}
