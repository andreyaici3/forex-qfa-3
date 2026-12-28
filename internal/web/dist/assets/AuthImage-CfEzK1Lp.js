import{k,l as w,r as f,n as R,j as p,q as U,v as j,s as S,x as $,a3 as y,a4 as x,a5 as A,d as v,T as M,P as u}from"./index-B7Or0NQc.js";function T(t){return String(t).match(/[\d.\-+]*\s*(.*)/)[1]||""}function L(t){return parseFloat(t)}function B(t){return k("MuiSkeleton",t)}w("MuiSkeleton",["root","text","rectangular","rounded","circular","pulse","wave","withChildren","fitContent","heightAuto"]);const E=t=>{const{classes:r,variant:e,animation:a,hasChildren:n,width:o,height:s}=t;return j({root:["root",e,a,n&&"withChildren",n&&!o&&"fitContent",n&&!s&&"heightAuto"]},B,r)},m=x`
  0% {
    opacity: 1;
  }

  50% {
    opacity: 0.4;
  }

  100% {
    opacity: 1;
  }
`,g=x`
  0% {
    transform: translateX(-100%);
  }

  50% {
    /* +0.5s of delay between each loop */
    transform: translateX(100%);
  }

  100% {
    transform: translateX(100%);
  }
`,X=typeof m!="string"?y`
        animation: ${m} 2s ease-in-out 0.5s infinite;
      `:null,O=typeof g!="string"?y`
        &::after {
          animation: ${g} 2s linear 0.5s infinite;
        }
      `:null,P=S("span",{name:"MuiSkeleton",slot:"Root",overridesResolver:(t,r)=>{const{ownerState:e}=t;return[r.root,r[e.variant],e.animation!==!1&&r[e.animation],e.hasChildren&&r.withChildren,e.hasChildren&&!e.width&&r.fitContent,e.hasChildren&&!e.height&&r.heightAuto]}})($(({theme:t})=>{const r=T(t.shape.borderRadius)||"px",e=L(t.shape.borderRadius);return{display:"block",backgroundColor:t.vars?t.vars.palette.Skeleton.bg:t.alpha(t.palette.text.primary,t.palette.mode==="light"?.11:.13),height:"1.2em",variants:[{props:{variant:"text"},style:{marginTop:0,marginBottom:0,height:"auto",transformOrigin:"0 55%",transform:"scale(1, 0.60)",borderRadius:`${e}${r}/${Math.round(e/.6*10)/10}${r}`,"&:empty:before":{content:'"\\00a0"'}}},{props:{variant:"circular"},style:{borderRadius:"50%"}},{props:{variant:"rounded"},style:{borderRadius:(t.vars||t).shape.borderRadius}},{props:({ownerState:a})=>a.hasChildren,style:{"& > *":{visibility:"hidden"}}},{props:({ownerState:a})=>a.hasChildren&&!a.width,style:{maxWidth:"fit-content"}},{props:({ownerState:a})=>a.hasChildren&&!a.height,style:{height:"auto"}},{props:{animation:"pulse"},style:X||{animation:`${m} 2s ease-in-out 0.5s infinite`}},{props:{animation:"wave"},style:{position:"relative",overflow:"hidden",WebkitMaskImage:"-webkit-radial-gradient(white, black)","&::after":{background:`linear-gradient(
                90deg,
                transparent,
                ${(t.vars||t).palette.action.hover},
                transparent
              )`,content:'""',position:"absolute",transform:"translateX(-100%)",bottom:0,left:0,right:0,top:0}}},{props:{animation:"wave"},style:O||{"&::after":{animation:`${g} 2s linear 0.5s infinite`}}}]}})),F=f.forwardRef(function(r,e){const a=R({props:r,name:"MuiSkeleton"}),{animation:n="pulse",className:o,component:s="span",height:c,style:h,variant:d="text",width:i,...l}=a,b={...a,animation:n,component:s,variant:d,hasChildren:!!l.children},C=E(b);return p.jsx(P,{as:s,ref:e,className:U(C.root,o),ownerState:b,...l,style:{width:i,height:c,...h}})});function I({src:t,alt:r,sx:e,onClick:a,onLoaded:n}){const[o,s]=f.useState(""),[c,h]=f.useState("");return f.useEffect(()=>{let d=!0,i="";if(s(""),h(""),!!t)return A(t).then(l=>{d&&(i=URL.createObjectURL(l),s(i),n?.(i))}).catch(l=>{d&&h(l.message||"Gagal memuat gambar")}),()=>{d=!1,i&&URL.revokeObjectURL(i)}},[t]),c?p.jsx(v,{sx:{p:2,border:"1px dashed",borderColor:"divider",borderRadius:1,...e},children:p.jsx(M,{variant:"caption",color:"error",children:c})}):o?p.jsx(v,{component:"img",src:o,alt:r||"signal",onClick:a?()=>a(o):void 0,sx:{width:"100%",maxHeight:420,objectFit:"contain",bgcolor:"action.hover",borderRadius:1,cursor:a?"zoom-in":"default",...e}}):p.jsx(F,{variant:"rectangular",width:"100%",height:180,sx:{borderRadius:1,...e}})}I.propTypes={src:u.string,alt:u.string,sx:u.object,onClick:u.func,onLoaded:u.func};export{I as A};
