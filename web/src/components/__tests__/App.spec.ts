import { flushPromises, mount } from "@vue/test-utils";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { createMemoryHistory } from "vue-router";

import { apiGetOwner, apiListMeetingTypes, type MeetingType, type Owner } from "@/api/generated";

import App from "../../App.vue";
import { createAppRouter } from "../../router";

vi.mock("@/api/generated", () => ({
  apiGetOwner: vi.fn(),
  apiListMeetingTypes: vi.fn(),
}));

type ListResult = Awaited<ReturnType<typeof apiListMeetingTypes>>;
type OwnerResult = Awaited<ReturnType<typeof apiGetOwner>>;

function ownerOk(owner: Owner): OwnerResult {
  return { data: owner, error: undefined } as OwnerResult;
}

function ownerFailed(): OwnerResult {
  return { data: undefined, error: "Internal Server Error" } as OwnerResult;
}

const meetingTypes: MeetingType[] = [
  {
    id: "0b6f3a52-6c1e-4d2a-9f0e-6a1d2c3b4e51",
    slug: "znakomstvo",
    name: "Знакомство",
    description: "Короткий звонок",
    durationMinutes: 15,
  },
  {
    id: "9a7e4f13-8b2c-4d5e-a6f7-2c3d4e5f6a73",
    slug: "razbor-proekta",
    name: "Разбор проекта",
    description: "Подробный разбор",
    durationMinutes: 60,
  },
  {
    id: "5d2c8e71-3a4b-4f6c-8e9d-1b2a3c4d5e62",
    slug: "dolgaya-sessiya",
    name: "Долгая сессия",
    description: "Полтора часа",
    durationMinutes: 90,
  },
];

function listOk(list: MeetingType[]): ListResult {
  return { data: { meetingTypes: list }, error: undefined } as ListResult;
}

function listFailed(): ListResult {
  return { data: undefined, error: "Internal Server Error" } as ListResult;
}

async function mountAt(path: string) {
  const router = createAppRouter(createMemoryHistory());
  await router.push(path);
  const wrapper = mount(App, { global: { plugins: [router] } });
  await flushPromises();
  return { wrapper, router };
}

beforeEach(() => {
  vi.mocked(apiListMeetingTypes).mockReset();
  vi.mocked(apiGetOwner).mockReset();
  vi.mocked(apiGetOwner).mockResolvedValue(
    ownerOk({ name: "Анна Смирнова", bio: "Консультирую по Go" }),
  );
});

describe("Каталог на главной", () => {
  it("показывает типы встреч в порядке ответа с названием, описанием и длительностью", async () => {
    vi.mocked(apiListMeetingTypes).mockResolvedValue(listOk(meetingTypes));

    const { wrapper } = await mountAt("/");

    const cards = wrapper.findAll('[data-testid="meeting-type"]');
    expect(cards.map((card) => card.find("h3").text())).toEqual([
      "Знакомство",
      "Разбор проекта",
      "Долгая сессия",
    ]);
    expect(cards[0]!.text()).toContain("Короткий звонок");
    expect(cards.map((card) => card.get('[data-testid="duration"]').text())).toEqual([
      "15 мин",
      "1 ч",
      "1 ч 30 мин",
    ]);
  });

  it("пока каталог загружается, показывает заглушки", async () => {
    vi.mocked(apiListMeetingTypes).mockReturnValue(new Promise(() => {}) as never);

    const { wrapper } = await mountAt("/");

    expect(wrapper.find('[data-testid="catalog-loading"]').exists()).toBe(true);
    expect(wrapper.findAll('[data-testid="meeting-type"]')).toHaveLength(0);
  });

  it("при ошибке показывает сообщение, а «Повторить» загружает каталог заново", async () => {
    vi.mocked(apiListMeetingTypes)
      .mockResolvedValueOnce(listFailed())
      .mockResolvedValueOnce(listOk(meetingTypes));

    const { wrapper } = await mountAt("/");
    expect(wrapper.get('[data-testid="catalog-error"]').text()).toContain(
      "Не удалось загрузить типы встреч",
    );

    await wrapper.get('[data-testid="catalog-error"] button').trigger("click");
    await flushPromises();

    expect(wrapper.find('[data-testid="catalog-error"]').exists()).toBe(false);
    expect(wrapper.findAll('[data-testid="meeting-type"]')).toHaveLength(3);
  });

  it("если запрос упал с исключением, тоже показывает ошибку", async () => {
    vi.mocked(apiListMeetingTypes).mockRejectedValue(new TypeError("Failed to fetch"));

    const { wrapper } = await mountAt("/");

    expect(wrapper.find('[data-testid="catalog-error"]').exists()).toBe(true);
  });

  it("если типов встреч нет, так и говорит", async () => {
    vi.mocked(apiListMeetingTypes).mockResolvedValue(listOk([]));

    const { wrapper } = await mountAt("/");

    expect(wrapper.get('[data-testid="catalog-empty"]').text()).toBe("Типов встреч пока нет");
  });
});

describe("Профиль Владельца на главной", () => {
  beforeEach(() => {
    vi.mocked(apiListMeetingTypes).mockResolvedValue(listOk(meetingTypes));
  });

  it("показывает имя, описание и инициалы Владельца", async () => {
    const { wrapper } = await mountAt("/");

    const header = wrapper.get('[data-testid="owner"]');
    expect(header.get("h1").text()).toBe("Анна Смирнова");
    expect(header.text()).toContain("Консультирую по Go");
    expect(header.get('[data-testid="owner-initials"]').text()).toBe("АС");
  });

  it("без описания показывает только имя", async () => {
    vi.mocked(apiGetOwner).mockResolvedValue(ownerOk({ name: "Анна Смирнова" }));

    const { wrapper } = await mountAt("/");

    expect(wrapper.get("h1").text()).toBe("Анна Смирнова");
    expect(wrapper.find('[data-testid="owner-bio"]').exists()).toBe(false);
  });

  it("если профиль не загрузился, показывает «Календарь звонков», а каталог работает", async () => {
    vi.mocked(apiGetOwner).mockResolvedValue(ownerFailed());

    const { wrapper } = await mountAt("/");

    expect(wrapper.get("h1").text()).toBe("Календарь звонков");
    expect(wrapper.find('[data-testid="owner"]').exists()).toBe(false);
    expect(wrapper.findAll('[data-testid="meeting-type"]')).toHaveLength(3);
  });

  it("если запрос профиля упал с исключением, тоже показывает «Календарь звонков»", async () => {
    vi.mocked(apiGetOwner).mockRejectedValue(new TypeError("Failed to fetch"));

    const { wrapper } = await mountAt("/");

    expect(wrapper.get("h1").text()).toBe("Календарь звонков");
  });
});

describe("Переход к записи по Слагу", () => {
  beforeEach(() => {
    vi.mocked(apiListMeetingTypes).mockResolvedValue(listOk(meetingTypes));
  });

  it("карточка типа встречи — ссылка на /book/<слаг>", async () => {
    const { wrapper, router } = await mountAt("/");

    const link = wrapper.findAll('[data-testid="meeting-type"]')[1]!.get("a");
    expect(link.attributes("href")).toBe("/book/razbor-proekta");

    await link.trigger("click");
    await flushPromises();

    expect(router.currentRoute.value.fullPath).toBe("/book/razbor-proekta");
    expect(wrapper.get('[data-testid="calendar-stub"]').text()).toContain(
      "Календарь скоро появится",
    );
  });

  it("страница записи открывается напрямую и ведёт назад в каталог", async () => {
    const { wrapper, router } = await mountAt("/book/konsultaciya");

    expect(wrapper.get('[data-testid="calendar-stub"]').text()).toContain(
      "Календарь скоро появится",
    );

    await wrapper.get('a[href="/"]').trigger("click");
    await flushPromises();

    expect(router.currentRoute.value.fullPath).toBe("/");
    expect(wrapper.findAll('[data-testid="meeting-type"]')).toHaveLength(3);
  });
});
