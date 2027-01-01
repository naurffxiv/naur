import logging
import time
from random import choice

import discord
from discord.ext.commands import Bot

from moddingway.constants import Role
from moddingway.services.exile_service import (
    delete_exile_by_id,
    exile_user,
    format_time_string,
    get_active_exiles,
    get_user_exiles,
    unexile_user,
)
from moddingway.settings import get_settings
from moddingway.util import (
    calculate_time_delta,
    is_user_moderator,
    log_info_and_add_field,
    user_has_role,
)
from moddingway.workers.autounexile import autounexile_users

from .helper import create_logging_embed, create_response_context

settings = get_settings()
logger = logging.getLogger(__name__)


ROULETTE_CONFIRM_COOLDOWN_SECONDS = 86400
ROULETTE_SPAM_COOLDOWN_SECONDS = 10

_roulette_cooldowns: dict[tuple[int | None, int], float] = {}


def _roulette_cooldown_key(interaction: discord.Interaction) -> tuple[int | None, int]:
    return (interaction.guild_id, interaction.user.id)


class RouletteDeleteView(discord.ui.View):
    def __init__(
        self,
        interaction: discord.Interaction,
        *args,
        **kwargs,
    ):
        super().__init__(*args, **kwargs)
        self.original_interaction = interaction
        self.cooldown_key = _roulette_cooldown_key(interaction)
        self.confirmed = False

    def _apply_confirm_cooldown(self):
        _roulette_cooldowns[self.cooldown_key] = (
            time.time() + ROULETTE_CONFIRM_COOLDOWN_SECONDS
        )

    @discord.ui.button(label="Confirm", style=discord.ButtonStyle.success)
    async def confirm_button_callback(
        self, interaction: discord.Interaction, button: discord.ui.Button
    ):
        self.confirmed = True
        self.stop()
        self.clear_items()
        await self.original_interaction.edit_original_response(view=self)

        if not isinstance(interaction.user, discord.Member):
            await interaction.response.send_message(
                "This command must be run in a server.", ephemeral=False
            )
            return

        cooldown_end = _roulette_cooldowns.get(self.cooldown_key, 0)
        if cooldown_end > time.time():
            await interaction.response.send_message(
                f"This command is on cooldown. Try again <t:{int(cooldown_end)}:R>.",
                ephemeral=True,
            )
            return

        self._apply_confirm_cooldown()

        safety_options = [True, True, True, True, True, False]
        exile_duration_options = [1, 6, 12, 18, 24]
        safety_choice = choice(safety_options)
        duration_choice = choice(exile_duration_options)
        duration_string = f"{duration_choice}hour"
        reason = "lost roulette"

        if safety_choice:
            await interaction.response.send_message(
                f"<@{interaction.user.id}> has tested their luck and lives another day...",
                ephemeral=False,
            )
            return
        if user_has_role(interaction.user, Role.MOD):
            await interaction.response.send_message(
                f"<@{interaction.user.id}> has tested their luck and has utterly failed! <@{interaction.user.id}> has been sent into exile for {duration_choice} hour(s).",
                ephemeral=False,
            )
            return
        async with create_response_context(interaction, False) as response_message:
            channel_mention = getattr(
                interaction.channel, "mention", "#unknown-channel"
            )
            async with create_logging_embed(
                interaction,
                action="/roulette",
                duration=format_time_string(duration_string),
                custom_response=f"User <@{interaction.user.id}> lost a roulette in {channel_mention} and was exiled.",
                reason=reason,
            ) as logging_embed:
                exile_duration = calculate_time_delta(duration_string)
                if exile_duration is None:
                    response_message.set_string("Invalid exile duration.")
                    return
                error_message = await exile_user(
                    logging_embed, interaction.user, exile_duration, reason
                )

                if error_message:
                    logger.error(f"An error occurred: {error_message}")
                    response_message.set_string(
                        "An error occurred while processing the command."
                    )
                    return
                else:
                    response_message.set_string(
                        f"<@{interaction.user.id}> has tested their luck and has utterly failed! <@{interaction.user.id}> has been sent into exile for {duration_choice} hour(s)."
                    )

    @discord.ui.button(label="Cancel", style=discord.ButtonStyle.danger)
    async def cancel_button_callback(
        self, interaction: discord.Interaction, button: discord.ui.Button
    ):
        self.stop()
        self.clear_items()
        await self.original_interaction.edit_original_response(view=self)
        async with create_response_context(interaction) as response_message:
            response_message.set_string("Roulette cancelled")

    async def on_timeout(self):
        original = self.original_interaction
        self.clear_items()
        try:
            await original.edit_original_response(
                content="Roulette prompt timed out.", view=self
            )
        except Exception:
            logger.warning("Could not edit roulette prompt after timeout.")


def create_exile_commands(bot: Bot) -> None:
    @bot.tree.command()
    @discord.app_commands.check(is_user_moderator)
    @discord.app_commands.describe(user="User being exiled")
    async def unexile(interaction: discord.Interaction, user: discord.Member):
        """Unexile the specified user."""

        async with create_response_context(interaction) as response_message:
            async with create_logging_embed(interaction, user=user) as logging_embed:
                error_message = await unexile_user(logging_embed, user)

                response_message.set_string(
                    error_message or f"Successfully unexiled {user.mention}"
                )

    @bot.tree.command()
    @discord.app_commands.check(is_user_moderator)
    @discord.app_commands.describe(
        user="User being exiled",
        duration="Enter a value between 1 and 99 followed by sec, min, hour, or day. Examples: 1sec, 1min, 1hour, 1day.",
        reason="Reason for exile",
    )
    async def exile(
        interaction: discord.Interaction,
        user: discord.Member,
        duration: str,
        reason: str,
    ):
        """Exile the specified user."""
        exile_duration = calculate_time_delta(duration)
        if duration and not exile_duration:
            await interaction.response.send_message(
                "Invalid exile duration given, duration should be in the form value between 1 and 99 followed by sec, min, hour, or day. Examples: 1sec, 1min, 1hour, 1day. No action will be taken",
                ephemeral=True,
            )
            return
        if user_has_role(user, Role.MOD):
            logger.warning(
                f"{interaction.user.id} used the exile command on {user.id}, it failed because targeted user is a mod."
            )
            await interaction.response.send_message(
                f"Unable to exile {user.mention}: You cannot exile a mod.",
                ephemeral=True,
            )
            return
        async with create_response_context(interaction) as response_message:
            async with create_logging_embed(
                interaction,
                user=user,
                duration=format_time_string(duration),
                reason=reason,
            ) as logging_embed:
                if exile_duration is None:
                    response_message.set_string("Invalid exile duration.")
                    return
                error_message = await exile_user(
                    logging_embed, user, exile_duration, reason
                )

                response_message.set_string(
                    error_message or f"Successfully exiled {user.mention}"
                )

    @bot.tree.command()
    @discord.app_commands.checks.cooldown(
        1,
        ROULETTE_SPAM_COOLDOWN_SECONDS,
        key=lambda i: (i.guild_id, i.user.id),
    )
    async def roulette(interaction: discord.Interaction):
        """Test your luck, fail and be exiled..."""
        retry_after = (
            _roulette_cooldowns.get(_roulette_cooldown_key(interaction), 0)
            - time.time()
        )
        if retry_after > 0:
            remaining_time = int(retry_after) + int(time.time())
            await interaction.response.send_message(
                f"This command is on cooldown. Try again <t:{remaining_time}:R>.",
                ephemeral=True,
            )
            return
        await interaction.response.send_message(
            "Are you sure you want to do this? You have a 1/6 chance in being exiled for up to 24 hours.",
            view=RouletteDeleteView(
                interaction=interaction,
                timeout=30,
            ),
            ephemeral=True,
        )

    @bot.tree.command()
    @discord.app_commands.check(is_user_moderator)
    @discord.app_commands.describe(user="User whose logged exile are being viewed")
    async def view_logged_exiles(interaction: discord.Interaction, user: discord.User):
        """View logged exiles of a user."""

        async with create_response_context(interaction) as response_message:
            try:
                msg = await get_user_exiles(user)
                response_message.set_string(msg)
            except Exception as e:
                logger.error(f"Error in get_user_exiles: {e!s}")
                async with create_logging_embed(interaction, user=user, error=f"{e!s}"):
                    response_message.set_string(
                        "An error occurred while fetching user exiles."
                    )

    @bot.tree.command()
    @discord.app_commands.check(is_user_moderator)
    async def view_active_exiles(interaction: discord.Interaction):
        """View all active exiles for all users."""

        async with create_response_context(interaction) as response_message:
            msg = await get_active_exiles()

            response_message.set_string(msg)

    @bot.tree.command()
    @discord.app_commands.check(is_user_moderator)
    async def delete_exile(interaction: discord.Interaction, exile_id: int):
        """Delete a past exile from the database."""

        async with create_response_context(interaction) as response_message:
            async with create_logging_embed(
                interaction,
                exile_id=exile_id,
            ) as logging_embed:
                result = await delete_exile_by_id(logging_embed, exile_id)
                response_message.set_string(result)

    @bot.tree.command()
    @discord.app_commands.check(is_user_moderator)
    async def run_auto_unexile(interaction: discord.Interaction):
        """Run the auto unexile task manually."""

        async with create_response_context(interaction) as response_message:
            async with create_logging_embed(
                interaction,
            ) as logging_embed:
                result = await autounexile_users(bot)
                log_info_and_add_field(logging_embed, logger, "Result", result)
            response_message.set_string(result)
