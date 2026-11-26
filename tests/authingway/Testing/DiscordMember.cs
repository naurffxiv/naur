// Licensed to the NAUR Contributors under one or more agreements.
// The NAUR Contributors licenses this file to you under the MIT license.
// See the LICENSE file in the project root for more information.

using Naur.Authingway.Configuration.Discord;

namespace Naur.Authingway.Tests.Testing;

/// <summary>
/// The guild member an interaction comes from.
/// </summary>
/// <param name="GuildId">The guild the interaction is sent from.</param>
/// <param name="RoleIds">The member's role identifiers.</param>
public sealed record DiscordMember(ulong GuildId, IReadOnlyList<ulong> RoleIds)
{
    /// <summary>
    /// Gets a member of an arbitrary guild with no roles, for tests that ignore authorization.
    /// </summary>
    public static DiscordMember Anyone { get; } = new(1, []);

    /// <summary>
    /// Creates an admin of the configured guild.
    /// </summary>
    /// <param name="config">The Discord configuration.</param>
    /// <returns>The member.</returns>
    public static DiscordMember Admin(DiscordConfig config)
    {
        return new(config.GuildId, [config.Roles[DiscordRole.Admin]]);
    }
}
