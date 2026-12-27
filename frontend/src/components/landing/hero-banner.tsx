import Image from "next/image";
import { sourceSerif } from "@/lib/fonts";

const SCENE_WIDTH = 1358;
const SCENE_HEIGHT = 280;

const sprites = [
  { src: "/banner/ground-dashes.svg", left: 0, top: 245, width: 1355, height: 35 },
  { src: "/banner/letter-n.svg", left: 0, top: 62, width: 120, height: 168 },
  { src: "/banner/letter-e.svg", left: 144, top: 62, width: 120, height: 168 },
  { src: "/banner/letter-e.svg", left: 288, top: 62, width: 120, height: 168 },
  { src: "/banner/letter-t.svg", left: 432, top: 62, width: 120, height: 168 },
  { src: "/banner/letter-k.svg", left: 576, top: 62, width: 120, height: 168 },
  { src: "/banner/letter-o-cat.svg", left: 720, top: 38, width: 192, height: 192 },
  { src: "/banner/agave.svg", left: 1154, top: 190, width: 65, height: 40 },
  { src: "/banner/column-cactus.svg", left: 1229, top: 150, width: 50, height: 80 },
  { src: "/banner/barrel-cactus.svg", left: 1293, top: 175, width: 65, height: 55 },
];

const percent = (value: number, total: number) => `${(value / total) * 100}%`;

export default function HeroBanner() {
  return (
    <section className={`${sourceSerif.className} @container mx-auto w-full max-w-[1358px]`}>
      <div className="relative">
        <div role="img" aria-label="Neetko" className="relative aspect-[1358/280] w-full">
          <div className="absolute top-[82.14%] h-[1.79%] w-full bg-[#757575]" />
          {sprites.map(({ src, left, top, width, height }) => (
            <Image
              key={`${src}-${left}`}
              src={src}
              alt=""
              width={width}
              height={height}
              loading="eager"
              className="absolute max-w-none"
              style={{
                left: percent(left, SCENE_WIDTH),
                top: percent(top, SCENE_HEIGHT),
                width: percent(width, SCENE_WIDTH),
                height: percent(height, SCENE_HEIGHT),
              }}
            />
          ))}
        </div>
        <div className="mt-6 flex flex-col items-start gap-5 @5xl:absolute @5xl:top-[10%] @5xl:left-[70.69%] @5xl:mt-0 @5xl:gap-[1.47cqw]">
          <p className="text-[18px] leading-[1.4] text-[#555] @5xl:w-[26.5cqw] @5xl:text-[1.767cqw]">
            If u wonder why this page look so white it because I bad at color theory ;3
          </p>
          {/* TODO: link to the novel list once it exists */}
          <a className="bg-[#5e5757] px-5 py-2.5 text-[16px] leading-[1.3] font-semibold text-white @5xl:px-[2.06cqw] @5xl:py-[1.03cqw] @5xl:text-[1.473cqw]">
            Start reading
          </a>
        </div>
      </div>
    </section>
  );
}
