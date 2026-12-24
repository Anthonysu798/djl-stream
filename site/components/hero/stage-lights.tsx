'use client';

import { useReducedMotion } from 'motion/react';
import { useEffect, useRef } from 'react';

// A stage drawn on the graphics card, so there is no video file to download.
// Before a show one work light hangs in the haze. Going live brings the lights up.
const VERTEX = 'attribute vec2 p;void main(){gl_Position=vec4(p,0.,1.);}';
const FRAGMENT = `
precision highp float;
uniform vec2 size;
uniform float time;
uniform float show;

float hash(vec2 p){return fract(sin(dot(p,vec2(127.1,311.7)))*43758.5453);}
float noise(vec2 p){
  vec2 i=floor(p),f=fract(p);
  f=f*f*(3.-2.*f);
  return mix(mix(hash(i),hash(i+vec2(1,0)),f.x),mix(hash(i+vec2(0,1)),hash(i+vec2(1,1)),f.x),f.y);
}
float haze(vec2 p){
  return noise(p)*.5+noise(p*2.1+7.)*.3+noise(p*4.3+13.)*.2;
}
float lamp(vec2 uv,float x,float lean,float spread){
  vec2 d=uv-vec2(x,1.12);
  float fall=-d.y;
  float off=abs(d.x-fall*lean)/(spread*(fall+.12));
  return exp(-off*off*2.4)*exp(-fall*1.05);
}
void main(){
  vec2 uv=gl_FragCoord.xy/size;
  float wide=size.x/size.y;
  vec2 p=vec2((uv.x-.5)*wide,uv.y);
  float t=time*.32;
  float smoke=haze(vec2(p.x*1.6-t*.35,p.y*1.9+t*.18));
  vec3 color=vec3(.022,.018,.016);
  color+=vec3(1.,.42,.16)*lamp(p,-.62,.34+.22*sin(t*1.1),.24)*1.1;
  color+=vec3(1.,.72,.42)*lamp(p,.08,.16*sin(t*.8+1.6),.2)*.95;
  color+=vec3(.28,.5,.72)*lamp(p,.7,-.36+.2*sin(t*.9+3.1),.26)*.9;
  vec3 rest=vec3(.022,.018,.016)+vec3(1.,.87,.72)*lamp(p,0.,.03*sin(t*.5),.46)*.36;
  color=mix(rest,color,show);
  color*=.38+smoke*1.25;
  float crowd=.13+.028*noise(vec2(p.x*9.,1.))+.05*pow(noise(vec2(p.x*22.,4.+floor(t*.2))),3.);
  crowd+=.012*sin(p.x*31.+time*1.7)*noise(vec2(p.x*7.,time*.6));
  float people=smoothstep(crowd+.006,crowd-.006,uv.y);
  color+=vec3(1.,.55,.28)*exp(-abs(uv.y-crowd)*34.)*.16*smoke*show;
  color=mix(color,vec3(.012,.01,.009),people*show);
  color*=1.-.34*length(vec2(uv.x-.5,uv.y-.55));
  color+=(hash(gl_FragCoord.xy+fract(time))-.5)*.018;
  gl_FragColor=vec4(pow(max(color,0.),vec3(.86)),1.);
}`;

const program = (gl: WebGLRenderingContext) => {
  const linked = gl.createProgram();
  for (const [type, source] of [
    [gl.VERTEX_SHADER, VERTEX],
    [gl.FRAGMENT_SHADER, FRAGMENT],
  ] as const) {
    const shader = gl.createShader(type);
    if (!shader) return null;
    gl.shaderSource(shader, source);
    gl.compileShader(shader);
    gl.attachShader(linked, shader);
  }
  gl.linkProgram(linked);
  return gl.getProgramParameter(linked, gl.LINK_STATUS) ? linked : null;
};

export const StageLights = ({ on }: { on: boolean }) => {
  const ref = useRef<HTMLCanvasElement>(null);
  const still = useReducedMotion();
  const wanted = useRef(on);
  const wake = useRef<() => void>(undefined);

  useEffect(() => {
    wanted.current = on;
    wake.current?.();
  }, [on]);

  useEffect(() => {
    const canvas = ref.current;
    const gl = canvas?.getContext('webgl', { antialias: false, powerPreference: 'low-power' });
    const linked = gl && program(gl);
    if (!canvas || !gl || !linked) return undefined;
    gl.useProgram(linked);
    gl.bindBuffer(gl.ARRAY_BUFFER, gl.createBuffer());
    gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([-1, -1, 3, -1, -1, 3]), gl.STATIC_DRAW);
    const place = gl.getAttribLocation(linked, 'p');
    gl.enableVertexAttribArray(place);
    gl.vertexAttribPointer(place, 2, gl.FLOAT, false, 0, 0);
    const size = gl.getUniformLocation(linked, 'size');
    const time = gl.getUniformLocation(linked, 'time');
    const show = gl.getUniformLocation(linked, 'show');

    let frame = 0;
    let visible = true;
    let level = wanted.current ? 1 : 0;
    let last = 0;
    const draw = (now: number) => {
      frame = visible && !still ? requestAnimationFrame(draw) : 0;
      // The haze is slow: thirty pictures a second are enough.
      if (!still && now - last < 30) return;
      const target = wanted.current ? 1 : 0;
      level = still ? target : level + (target - level) * Math.min(1, (now - last) / 420);
      last = now;
      // Soft light needs no more than this many pixels.
      const width = Math.min(960, canvas.clientWidth);
      const height = Math.round((width * canvas.clientHeight) / Math.max(1, canvas.clientWidth));
      if (canvas.width !== width || canvas.height !== height) {
        canvas.width = width;
        canvas.height = height;
        gl.viewport(0, 0, width, height);
      }
      gl.uniform2f(size, width, height);
      gl.uniform1f(time, still ? 4 : now / 1000);
      gl.uniform1f(show, level);
      gl.drawArrays(gl.TRIANGLES, 0, 3);
    };
    const start = () => {
      frame ||= requestAnimationFrame(draw);
    };
    start();
    wake.current = start;
    const watcher = new IntersectionObserver(([entry]) => {
      visible = entry.isIntersecting;
      if (visible) start();
    });
    watcher.observe(canvas);
    return () => {
      watcher.disconnect();
      cancelAnimationFrame(frame);
    };
  }, [still]);

  return <canvas ref={ref} aria-hidden="true" className="absolute inset-0 size-full" />;
};
