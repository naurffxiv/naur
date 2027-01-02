from datetime import timedelta

import discord
import pytest
from discord.ext import commands
from pytest_mock.plugin import MockerFixture

from moddingway.commands import exile_commands

SPAM_COOLDOWN = exile_commands.ROULETTE_SPAM_COOLDOWN_SECONDS
CONFIRM_COOLDOWN = exile_commands.ROULETTE_CONFIRM_COOLDOWN_SECONDS


class RouletteHarness:
    """Runs the registered /roulette command as one member, on a fake clock."""

    def __init__(self, mocker: MockerFixture, member):
        self.mocker = mocker
        self.member = member
        self.now = 1_000_000.0
        bot = commands.Bot("!", intents=discord.Intents.none())
        exile_commands.create_exile_commands(bot)
        self.command = bot.tree.get_command("roulette")

    def _interaction(self):
        interaction = self.mocker.Mock(guild_id=1, user=self.member)
        interaction.created_at.timestamp.return_value = self.now
        interaction.response.send_message = self.mocker.AsyncMock()
        interaction.edit_original_response = self.mocker.AsyncMock()
        interaction.original_response = self.mocker.AsyncMock()
        return interaction

    async def run(self):
        """Return the message sent and the prompt's view, if one was shown."""
        interaction = self._interaction()
        for check in self.command.checks:
            await discord.utils.maybe_coroutine(check, interaction)
        await self.command.callback(interaction)
        sent = interaction.response.send_message.call_args
        return sent.args[0], sent.kwargs.get("view")

    async def open_prompt(self):
        message, view = await self.run()
        assert view is not None, f"expected a prompt, got: {message}"
        return view

    async def press(self, view, label: str) -> str:
        interaction = self._interaction()
        button = next(item for item in view.children if item.label == label)
        await button.callback(interaction)
        return interaction.response.send_message.call_args.args[0]


@pytest.fixture
def roulette(mocker: MockerFixture, create_member):
    harness = RouletteHarness(mocker, create_member(id=42))
    mocker.patch.dict(exile_commands._roulette_cooldowns, clear=True)
    mocker.patch.object(exile_commands, "time").time.side_effect = lambda: harness.now
    mocker.patch.object(
        exile_commands, "choice", side_effect=lambda options: options[0]
    )
    return harness


def test_roulette__cooldown_lengths():
    assert timedelta(seconds=SPAM_COOLDOWN) == timedelta(seconds=10)
    assert timedelta(seconds=CONFIRM_COOLDOWN) == timedelta(hours=24)


@pytest.mark.asyncio
async def test_roulette__confirm_starts_24h_cooldown(roulette):
    view = await roulette.open_prompt()
    assert "lives another day" in await roulette.press(view, "Confirm")

    roulette.now += CONFIRM_COOLDOWN - 1
    message, view = await roulette.run()
    assert view is None
    assert "on cooldown" in message

    roulette.now += SPAM_COOLDOWN + 1
    await roulette.open_prompt()


@pytest.mark.asyncio
@pytest.mark.parametrize("dismissal", ["cancel", "timeout"])
async def test_roulette__dismissed_prompt_only_hits_spam_guard(roulette, dismissal):
    view = await roulette.open_prompt()
    if dismissal == "cancel":
        await roulette.press(view, "Cancel")
    else:
        await view.on_timeout()

    roulette.now += SPAM_COOLDOWN - 1
    with pytest.raises(discord.app_commands.CommandOnCooldown):
        await roulette.run()

    roulette.now += 2
    await roulette.open_prompt()


@pytest.mark.asyncio
async def test_roulette__second_open_prompt_cannot_be_confirmed(roulette):
    first = await roulette.open_prompt()
    roulette.now += SPAM_COOLDOWN + 1
    second = await roulette.open_prompt()

    assert "lives another day" in await roulette.press(first, "Confirm")
    assert "on cooldown" in await roulette.press(second, "Confirm")
